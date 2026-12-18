package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/credits/models"
	"github.com/Mobtale/mobtale-backend/internal/credits/rules"
	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
	ledgerposting "github.com/Mobtale/mobtale-backend/internal/ledger/posting"
)

// ExpireDue expires, oldest first, the credits every wallet earned more than
// ExpireAfter before now and has not spent or reserved. It walks all wallets
// with old credits, batch at a time; one wallet's failure does not stop the
// others and is returned with theirs. It does nothing when expiry is off.
func (e *Expiry) ExpireDue(ctx context.Context, now time.Time, batch int) (models.ExpiryCounts, error) {
	var counts models.ExpiryCounts
	if e.settings.ExpireAfter <= 0 {
		return counts, nil
	}
	cutoff := now.Add(-e.settings.ExpireAfter)
	var failures []error
	var after int64
	for {
		wallets, err := e.ledger.AccountsCreditedBefore(ctx, ledgermodels.AccountUserCredits, cutoff, after, batch)
		if err != nil {
			return counts, errors.Join(append(failures, err)...)
		}
		for _, w := range wallets {
			expired, err := e.expireWallet(ctx, w, cutoff)
			if err != nil {
				failures = append(failures, fmt.Errorf("wallet account %d: %w", w.ID, err))
				continue
			}
			if expired > 0 {
				counts.Wallets++
				counts.ExpiredPaise += expired
			}
		}
		if len(wallets) < batch {
			return counts, errors.Join(failures...)
		}
		after = wallets[len(wallets)-1].ID
	}
}

// expireWallet holds the wallet's redemption lock while it works, so no
// reservation can be made against credits it is about to expire.
func (e *Expiry) expireWallet(ctx context.Context, wallet ledgermodels.Account, cutoff time.Time) (int64, error) {
	var expired int64
	err := pgx.BeginFunc(ctx, e.pool, func(tx pgx.Tx) error {
		if err := e.locks.LockWallet(ctx, tx, wallet.OwnerRef); err != nil {
			return fmt.Errorf("lock wallet: %w", err)
		}
		flows, err := e.ledger.AccountFlowsInTx(ctx, tx, wallet.ID, cutoff)
		if err != nil {
			return err
		}
		reserved, err := e.reservations.ReservedPaise(ctx, wallet.OwnerRef)
		if err != nil {
			return fmt.Errorf("reserved credits: %w", err)
		}
		amount := rules.ExpirablePaise(flows.CreditedBefore, flows.DebitedTotal, reserved, e.settings.CreditValuePaise)
		if amount == 0 {
			return nil
		}
		to, err := e.expiredTo(ctx, tx, wallet.OwnerRef)
		if err != nil {
			return err
		}
		entries, err := ledgerposting.ExpireCredits(wallet.ID, to.ID, amount)
		if err != nil {
			return err
		}
		_, err = e.ledger.PostInTx(ctx, tx, ledgermodels.PostRequest{
			Kind:           models.LedgerKindExpiry,
			IdempotencyKey: rules.ExpiryKey(wallet.ID, flows.DebitedTotal),
			Entries:        entries,
			Metadata:       map[string]any{models.MetadataExpiredBefore: cutoff.UTC().Format(time.RFC3339)},
		})
		if err != nil {
			return fmt.Errorf("post expiry: %w", err)
		}
		expired = amount
		return nil
	})
	return expired, err
}

// expiredTo is the account that keeps the value of a user's expired credits:
// Mobtale's revenue for live credits, the publisher's sandbox funding for
// sandbox credits.
func (e *Expiry) expiredTo(ctx context.Context, tx pgx.Tx, partnerUserID string) (ledgermodels.Account, error) {
	scope, err := e.scopes.WalletScope(ctx, partnerUserID)
	if err != nil {
		return ledgermodels.Account{}, fmt.Errorf("wallet scope: %w", err)
	}
	if scope.Environment == models.EnvironmentSandbox {
		return e.ledger.EnsureAccountInTx(ctx, tx, ledgermodels.AccountSandboxFunding, scope.PublisherID, true)
	}
	return e.ledger.EnsureAccountInTx(ctx, tx, ledgermodels.AccountMobtaleRevenue, models.MobtaleOwnerRef, false)
}

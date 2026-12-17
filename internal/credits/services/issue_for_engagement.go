package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/credits/models"
	"github.com/Mobtale/mobtale-backend/internal/credits/rules"
	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
	ledgerposting "github.com/Mobtale/mobtale-backend/internal/ledger/posting"
)

// IssueForEngagement pays a verified engagement inside the caller's
// transaction, once per engagement however often it is retried. A live
// engagement moves its price out of the campaign's budget and splits it
// between the user, the publisher and Mobtale. A sandbox engagement pays only
// the reward, from the publisher's sandbox funding, and charges no brand.
func (c *Credits) IssueForEngagement(ctx context.Context, tx pgx.Tx, p models.EngagementPayment) (models.Issued, error) {
	rewardPaise := p.RewardCredits * c.settings.CreditValuePaise
	wallet, err := c.ledger.EnsureAccountInTx(ctx, tx, ledgermodels.AccountUserCredits, p.PartnerUserID, false)
	if err != nil {
		return models.Issued{}, err
	}
	kind, entries, err := c.engagementEntries(ctx, tx, p, wallet.ID, rewardPaise)
	if err != nil {
		return models.Issued{}, err
	}
	_, err = c.ledger.PostInTx(ctx, tx, ledgermodels.PostRequest{
		Kind:           kind,
		IdempotencyKey: rules.EngagementKey(p.EngagementID),
		Entries:        entries,
		Metadata: map[string]any{
			models.MetadataEngagementID: p.EngagementID,
			models.MetadataCampaignID:   p.CampaignID,
			models.MetadataBrandName:    p.BrandName,
		},
	})
	if errors.Is(err, ledgermodels.ErrInsufficientFunds) {
		return models.Issued{}, models.ErrBudgetExhausted
	}
	if err != nil {
		return models.Issued{}, fmt.Errorf("pay engagement: %w", err)
	}
	balancePaise, err := c.ledger.BalanceInTx(ctx, tx, wallet.ID)
	if err != nil {
		return models.Issued{}, err
	}
	reserved, err := c.reservedPaise(ctx, p.PartnerUserID)
	if err != nil {
		return models.Issued{}, err
	}
	return models.Issued{
		CreditsEarned:    p.RewardCredits,
		AvailableCredits: rules.CreditsOf(balancePaise-reserved, c.settings.CreditValuePaise),
	}, nil
}

func (c *Credits) engagementEntries(ctx context.Context, tx pgx.Tx, p models.EngagementPayment, walletID, rewardPaise int64) (string, []ledgermodels.Entry, error) {
	if p.Environment == models.EnvironmentSandbox {
		funding, err := c.ledger.EnsureAccountInTx(ctx, tx, ledgermodels.AccountSandboxFunding, p.PublisherID, true)
		if err != nil {
			return "", nil, err
		}
		entries, err := ledgerposting.SandboxEngagement(funding.ID, walletID, rewardPaise)
		return models.LedgerKindSandboxEngagement, entries, err
	}
	split, err := ledgerposting.SplitEngagement(p.PricePaise, rewardPaise, c.settings.PublisherShareBasisPoints)
	if err != nil {
		return "", nil, err
	}
	publisher, err := c.ledger.EnsureAccountInTx(ctx, tx, ledgermodels.AccountPublisherPayable, p.PublisherID, false)
	if err != nil {
		return "", nil, err
	}
	mobtale, err := c.ledger.EnsureAccountInTx(ctx, tx, ledgermodels.AccountMobtaleRevenue, models.MobtaleOwnerRef, false)
	if err != nil {
		return "", nil, err
	}
	entries, err := ledgerposting.VerifiedEngagement(ledgermodels.EngagementAccounts{
		CampaignBudget:   p.BudgetAccountID,
		UserCredits:      walletID,
		PublisherPayable: publisher.ID,
		MobtaleRevenue:   mobtale.ID,
	}, split)
	return models.LedgerKindEngagement, entries, err
}

// Package ledger is Mobtale's double-entry ledger.
//
// Every movement of money or credits is one balanced transaction: its entries
// sum to zero, it carries an idempotency key, and it commits atomically. This
// package is the only code allowed to write the ledger tables.
//
// Amounts are int64 in the smallest currency unit (paise for INR). Never use
// floats for money.
package ledger

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/ledger/posting"
)

// Account types used across Mobtale. New types can be added freely; they are
// plain strings in the database.
const (
	AccountBrandCash        = "brand_cash"        // money a brand has paid in (external, may go negative)
	AccountCampaignBudget   = "campaign_budget"   // funded, unspent campaign budget
	AccountUserCredits      = "user_credits"      // a user's partner-scoped credits
	AccountRedeemedCredits  = "redeemed_credits"  // credits spent at a publisher, owed to that publisher
	AccountPublisherPayable = "publisher_payable" // revenue share owed to a publisher
	AccountMobtaleRevenue   = "mobtale_revenue"   // Mobtale's retained margin
	AccountSettlement       = "settlement"        // cash paid out (external, may go negative)
)

// Validation errors are defined in the posting package and re-exported here.
var (
	ErrNoEntries  = posting.ErrNoEntries
	ErrUnbalanced = posting.ErrUnbalanced
	ErrZeroAmount = posting.ErrZeroAmount
	ErrMissingKey = posting.ErrMissingKey
)

var (
	ErrInsufficientFunds   = errors.New("ledger: insufficient funds")
	ErrIdempotencyConflict = errors.New("ledger: idempotency key reused with different entries")
	ErrAccountNotFound     = errors.New("ledger: account not found")
	ErrCurrencyMismatch    = errors.New("ledger: entries span more than one currency")
)

// Entry moves Amount into (positive) or out of (negative) one account.
type Entry = posting.Entry

// PostRequest is one balanced, idempotent ledger transaction.
type PostRequest struct {
	Kind           string // e.g. "engagement_verified", "redemption_confirmed"
	IdempotencyKey string // unique per business operation
	Entries        []Entry
	Metadata       map[string]any
}

// PostResult describes the committed transaction.
type PostResult struct {
	TransactionID int64
	// Replayed is true when the key had already been posted with the same
	// entries; nothing moved this time and the original result is returned.
	Replayed bool
}

// Account is a ledger account and its current cached balance.
type Account struct {
	ID            int64
	Type          string
	OwnerRef      string
	Currency      string
	Balance       int64
	AllowNegative bool
}

// Ledger posts transactions and reads balances.
type Ledger struct {
	pool *pgxpool.Pool
}

// New returns a Ledger backed by the given pool.
func New(pool *pgxpool.Pool) *Ledger { return &Ledger{pool: pool} }

// EnsureAccount returns the account for (type, owner, currency), creating it if
// needed. allowNegative is applied only when the account is created.
func (l *Ledger) EnsureAccount(ctx context.Context, accType, ownerRef, currency string, allowNegative bool) (Account, error) {
	if currency == "" {
		currency = "INR"
	}
	var a Account
	err := l.pool.QueryRow(ctx, `
		INSERT INTO ledger_accounts (type, owner_ref, currency, allow_negative)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (type, owner_ref, currency) DO UPDATE SET type = EXCLUDED.type
		RETURNING id, type, owner_ref, currency, balance, allow_negative`,
		accType, ownerRef, currency, allowNegative,
	).Scan(&a.ID, &a.Type, &a.OwnerRef, &a.Currency, &a.Balance, &a.AllowNegative)
	if err != nil {
		return Account{}, fmt.Errorf("ensure account: %w", err)
	}
	return a, nil
}

// Balance returns an account's current balance.
func (l *Ledger) Balance(ctx context.Context, accountID int64) (int64, error) {
	var bal int64
	err := l.pool.QueryRow(ctx, `SELECT balance FROM ledger_accounts WHERE id = $1`, accountID).Scan(&bal)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrAccountNotFound
	}
	return bal, err
}

// Post commits one balanced transaction exactly once per idempotency key.
//
// A retry with the same key and the same entries returns the original
// transaction with Replayed=true. The same key with different entries returns
// ErrIdempotencyConflict. A debit that would take a non-negative account below
// zero returns ErrInsufficientFunds and nothing is written.
func (l *Ledger) Post(ctx context.Context, req PostRequest) (PostResult, error) {
	if err := posting.Validate(req.IdempotencyKey, req.Entries); err != nil {
		return PostResult{}, err
	}
	hash := posting.Hash(req.Kind, req.Entries)

	meta := req.Metadata
	if meta == nil {
		meta = map[string]any{}
	}
	metaJSON, err := json.Marshal(meta)
	if err != nil {
		return PostResult{}, fmt.Errorf("ledger: metadata: %w", err)
	}

	tx, err := l.pool.Begin(ctx)
	if err != nil {
		return PostResult{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // rollback after commit is a no-op

	// Claim the idempotency key. If another transaction holds it, this insert
	// waits for that transaction to finish, then does nothing.
	var txnID int64
	err = tx.QueryRow(ctx, `
		INSERT INTO ledger_transactions (kind, idempotency_key, request_hash, metadata)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (idempotency_key) DO NOTHING
		RETURNING id`,
		req.Kind, req.IdempotencyKey, hash, metaJSON,
	).Scan(&txnID)
	if errors.Is(err, pgx.ErrNoRows) {
		return l.replay(ctx, tx, req.IdempotencyKey, hash)
	}
	if err != nil {
		return PostResult{}, fmt.Errorf("ledger: insert transaction: %w", err)
	}

	// Lock every touched account in id order, so concurrent posts cannot deadlock.
	ids := posting.AccountIDs(req.Entries)
	rows, err := tx.Query(ctx, `
		SELECT id, currency, balance, allow_negative
		FROM ledger_accounts
		WHERE id = ANY($1)
		ORDER BY id
		FOR UPDATE`, ids)
	if err != nil {
		return PostResult{}, fmt.Errorf("ledger: lock accounts: %w", err)
	}
	type locked struct {
		currency      string
		balance       int64
		allowNegative bool
	}
	accounts := make(map[int64]locked, len(ids))
	for rows.Next() {
		var id int64
		var a locked
		if err := rows.Scan(&id, &a.currency, &a.balance, &a.allowNegative); err != nil {
			rows.Close()
			return PostResult{}, err
		}
		accounts[id] = a
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return PostResult{}, err
	}
	if len(accounts) != len(ids) {
		return PostResult{}, ErrAccountNotFound
	}

	// All entries must be in one currency.
	var currency string
	for _, a := range accounts {
		if currency == "" {
			currency = a.currency
		} else if a.currency != currency {
			return PostResult{}, ErrCurrencyMismatch
		}
	}

	// Apply net changes per account and check balances before writing.
	net := posting.NetByAccount(req.Entries)
	for id, delta := range net {
		a := accounts[id]
		if !a.allowNegative && a.balance+delta < 0 {
			return PostResult{}, ErrInsufficientFunds
		}
	}

	batch := &pgx.Batch{}
	for _, e := range req.Entries {
		batch.Queue(`INSERT INTO ledger_entries (transaction_id, account_id, amount) VALUES ($1, $2, $3)`,
			txnID, e.AccountID, e.Amount)
	}
	for _, id := range ids {
		if delta := net[id]; delta != 0 {
			batch.Queue(`UPDATE ledger_accounts SET balance = balance + $1 WHERE id = $2`, delta, id)
		}
	}
	if err := tx.SendBatch(ctx, batch).Close(); err != nil {
		return PostResult{}, fmt.Errorf("ledger: write entries: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return PostResult{}, fmt.Errorf("ledger: commit: %w", err)
	}
	return PostResult{TransactionID: txnID}, nil
}

func (l *Ledger) replay(ctx context.Context, tx pgx.Tx, key, hash string) (PostResult, error) {
	var id int64
	var storedHash string
	if err := tx.QueryRow(ctx,
		`SELECT id, request_hash FROM ledger_transactions WHERE idempotency_key = $1`, key,
	).Scan(&id, &storedHash); err != nil {
		return PostResult{}, fmt.Errorf("ledger: load existing transaction: %w", err)
	}
	if storedHash != hash {
		return PostResult{}, ErrIdempotencyConflict
	}
	return PostResult{TransactionID: id, Replayed: true}, nil
}

// IntegrityIssue is one problem found by CheckIntegrity.
type IntegrityIssue struct {
	Kind   string // "unbalanced_transaction" or "balance_mismatch"
	ID     int64  // transaction or account id
	Detail string
}

// CheckIntegrity verifies the two ledger invariants: every transaction sums to
// zero, and every account's cached balance equals the sum of its entries.
// Run it nightly from the worker; any issue should page someone.
func (l *Ledger) CheckIntegrity(ctx context.Context) ([]IntegrityIssue, error) {
	var issues []IntegrityIssue

	rows, err := l.pool.Query(ctx, `
		SELECT transaction_id, SUM(amount)
		FROM ledger_entries
		GROUP BY transaction_id
		HAVING SUM(amount) <> 0`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id, sum int64
		if err := rows.Scan(&id, &sum); err != nil {
			rows.Close()
			return nil, err
		}
		issues = append(issues, IntegrityIssue{Kind: "unbalanced_transaction", ID: id, Detail: "sum=" + strconv.FormatInt(sum, 10)})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows, err = l.pool.Query(ctx, `
		SELECT a.id, a.balance, COALESCE(SUM(e.amount), 0)
		FROM ledger_accounts a
		LEFT JOIN ledger_entries e ON e.account_id = a.id
		GROUP BY a.id, a.balance
		HAVING a.balance <> COALESCE(SUM(e.amount), 0)`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id, cached, actual int64
		if err := rows.Scan(&id, &cached, &actual); err != nil {
			rows.Close()
			return nil, err
		}
		issues = append(issues, IntegrityIssue{
			Kind: "balance_mismatch", ID: id,
			Detail: fmt.Sprintf("cached=%d entries=%d", cached, actual),
		})
	}
	rows.Close()
	return issues, rows.Err()
}

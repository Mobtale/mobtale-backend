package models

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// DeliverySource is decisioning, wired by internal/app.
type DeliverySource interface {
	// IssuedDelivery is ErrDeliveryInvalid unless the deliveryId was issued
	// to this user. It does not check expiry.
	IssuedDelivery(ctx context.Context, token string, r Requester) (Delivery, error)
	HoldDelivery(ctx context.Context, tx pgx.Tx, deliveryID string, until time.Time) error
	// CompleteDelivery is ErrDailyCapReached at a cap.
	CompleteDelivery(ctx context.Context, tx pgx.Tx, d Delivery, now time.Time) error
}

// CampaignSource is campaigns and tenancy, wired by internal/app.
type CampaignSource interface {
	CampaignTerms(ctx context.Context, campaignID string) (CampaignTerms, error)
}

// Wallet is credits, wired by internal/app. Pay is ErrBudgetExhausted when
// the campaign cannot pay.
type Wallet interface {
	Pay(ctx context.Context, tx pgx.Tx, p Payment) (Paid, error)
	// Reverse takes back what Pay paid for an engagement, once, and returns
	// the credits it took from the user.
	Reverse(ctx context.Context, tx pgx.Tx, r Reversal) (int64, error)
}

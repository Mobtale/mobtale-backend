package repository

import (
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/redemption/models"
)

const redemptionColumns = `id, publisher_id, environment, partner_user_id, order_ref, amount_credits, amount_paise,
	status, created_at, expires_at, decided_at, order_total_paise`

func scanRedemption(row pgx.Row) (models.Redemption, error) {
	var r models.Redemption
	err := row.Scan(&r.ID, &r.PublisherID, &r.Environment, &r.PartnerUserID, &r.OrderRef, &r.AmountCredits,
		&r.AmountPaise, &r.Status, &r.CreatedAt, &r.ExpiresAt, &r.DecidedAt, &r.OrderTotalPaise)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Redemption{}, models.ErrNotFound
	}
	return r, err
}

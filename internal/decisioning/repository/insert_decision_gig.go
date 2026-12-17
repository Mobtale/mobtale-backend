package repository

import "context"

const insertDecisionGigSQL = `
	INSERT INTO ad_decision_gigs (decision_id, rank, delivery_id) VALUES ($1, $2, $3)`

// InsertDecisionGig records that a decision offered a delivery at a rank.
func InsertDecisionGig(ctx context.Context, q Querier, decisionID string, rank int, deliveryID string) error {
	_, err := q.Exec(ctx, insertDecisionGigSQL, decisionID, rank, deliveryID)
	return err
}

package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

const insertDecisionSQL = `
	INSERT INTO ad_decisions (id, session_id, partner_user_id, publisher_id, app_id, placement_id,
	                          environment, max_gigs, candidate_count, empty_reason, created_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NULLIF($10, ''), $11)`

func InsertDecision(ctx context.Context, q Querier, d models.DecisionRecord) error {
	_, err := q.Exec(ctx, insertDecisionSQL, d.ID, d.SessionID, d.PartnerUserID, d.PublisherID, d.AppID,
		d.PlacementID, d.Environment, d.MaxGigs, d.CandidateCount, d.EmptyReason, d.CreatedAt)
	return err
}

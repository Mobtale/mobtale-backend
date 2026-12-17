package repository

import "context"

// The no-op update makes RETURNING give back the existing row's id.
const upsertPartnerUserSQL = `
	INSERT INTO partner_users (id, publisher_id, environment, partner_user_ref)
	VALUES ($1, $2, $3, $4)
	ON CONFLICT (publisher_id, environment, partner_user_ref)
	DO UPDATE SET partner_user_ref = EXCLUDED.partner_user_ref
	RETURNING id`

// UpsertPartnerUser returns the id of the user for this publisher,
// environment and ref, creating the user with newID the first time.
func UpsertPartnerUser(ctx context.Context, q Querier, newID, publisherID, environment, partnerUserRef string) (string, error) {
	var id string
	err := q.QueryRow(ctx, upsertPartnerUserSQL, newID, publisherID, environment, partnerUserRef).Scan(&id)
	return id, err
}

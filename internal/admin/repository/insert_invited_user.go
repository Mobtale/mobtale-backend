package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

const insertInvitedUserSQL = `
	INSERT INTO dashboard_users (id, name, role, brand_id, publisher_id, email, team_role, invite_code_hash, invite_expires_at, invited_by, created_at)
	VALUES ($1, $2, $3, nullif($4, ''), nullif($5, ''), $6, $7, $8, $9, $10, $11)`

// A taken email is ErrEmailTaken, an unknown brand ErrBrandNotFound and an
// unknown publisher ErrPublisherNotFound.
func InsertInvitedUser(ctx context.Context, q Querier, u models.DashboardUser, codeHash string, expiresAt time.Time, invitedBy string) error {
	_, err := q.Exec(ctx, insertInvitedUserSQL, u.ID, u.Name, u.Role, u.BrandID, u.PublisherID, u.Email, u.TeamRole, codeHash, expiresAt, invitedBy, u.CreatedAt)
	switch {
	case isUniqueViolationOn(err, "dashboard_users_email_key"):
		return models.ErrEmailTaken
	case isForeignKeyViolationOn(err, "dashboard_users_brand_fkey"):
		return models.ErrBrandNotFound
	case isForeignKeyViolationOn(err, "dashboard_users_publisher_fkey"):
		return models.ErrPublisherNotFound
	}
	return err
}

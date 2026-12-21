package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

// Locked so two sign-ins with the same email count their failures one after the other.
const findSignInAccountSQL = `
	SELECT ` + dashboardUserColumns + `, coalesce(password_hash, ''), coalesce(invite_code_hash, ''), invite_expires_at, failed_sign_ins, locked_until
	FROM dashboard_users
	WHERE email = $1 AND disabled_at IS NULL
	FOR UPDATE`

// An unknown or disabled email is ErrInvalidCredentials.
func FindSignInAccount(ctx context.Context, q Querier, email string) (models.SignInAccount, error) {
	var a models.SignInAccount
	u := &a.User
	err := q.QueryRow(ctx, findSignInAccountSQL, email).Scan(&u.ID, &u.Name, &u.Role, &u.BrandID, &u.PublisherID, &u.TokenPrefix, &u.CreatedAt, &u.DisabledAt,
		&u.Email, &u.TeamRole, &u.Invited, &a.PasswordHash, &a.InviteCodeHash, &a.InviteExpiresAt, &a.FailedSignIns, &a.LockedUntil)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.SignInAccount{}, models.ErrInvalidCredentials
	}
	return a, err
}

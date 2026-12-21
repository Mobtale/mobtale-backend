package models

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// ProfileNotifier is told, inside the change's transaction, that a
// publisher's details changed, so the team and Mobtale can check it was meant.
type ProfileNotifier interface {
	ProfileChanged(ctx context.Context, tx pgx.Tx, change ChangeNotice) error
}

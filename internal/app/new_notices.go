package app

import (
	"github.com/jackc/pgx/v5/pgxpool"

	noticemodels "github.com/Mobtale/mobtale-backend/internal/notices/models"
	noticeservices "github.com/Mobtale/mobtale-backend/internal/notices/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
)

// Notification and announcement lists are dashboard lists, so they share the admin page sizes.
func NewNotices(pool *pgxpool.Pool, admin config.Admin) *noticeservices.Notices {
	return noticeservices.NewNotices(pool, noticemodels.Settings{
		PageSizeDefault: admin.PageSizeDefault,
		PageSizeMax:     admin.PageSizeMax,
	})
}

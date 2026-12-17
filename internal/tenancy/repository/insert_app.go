package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

const insertAppSQL = `
	INSERT INTO apps (id, publisher_id, name, platform)
	VALUES ($1, $2, $3, $4)
	RETURNING created_at`

func InsertApp(ctx context.Context, q Querier, app models.App) (models.App, error) {
	err := q.QueryRow(ctx, insertAppSQL, app.ID, app.PublisherID, app.Name, app.Platform).Scan(&app.CreatedAt)
	if isForeignKeyViolation(err) {
		return models.App{}, models.ErrPublisherNotFound
	}
	return app, err
}

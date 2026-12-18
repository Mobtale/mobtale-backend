package repository

import (
	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

func scanEmergencyStop(row pgx.Row) (models.EmergencyStop, error) {
	var s models.EmergencyStop
	err := row.Scan(&s.ID, &s.Reason, &s.StartedBy, &s.StartedAt, &s.ClearedBy, &s.ClearedAt)
	return s, err
}

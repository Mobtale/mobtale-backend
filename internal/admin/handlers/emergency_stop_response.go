package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

type emergencyStopResponse struct {
	ID        string     `json:"id"`
	Reason    string     `json:"reason"`
	StartedBy string     `json:"startedBy"`
	StartedAt time.Time  `json:"startedAt"`
	ClearedBy string     `json:"clearedBy,omitempty"`
	ClearedAt *time.Time `json:"clearedAt,omitempty"`
}

func newEmergencyStopResponse(s models.EmergencyStop) emergencyStopResponse {
	return emergencyStopResponse{
		ID: s.ID, Reason: s.Reason, StartedBy: s.StartedBy, StartedAt: s.StartedAt,
		ClearedBy: s.ClearedBy, ClearedAt: s.ClearedAt,
	}
}

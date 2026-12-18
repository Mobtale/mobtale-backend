package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

type auditEntryResponse struct {
	ID         int64             `json:"id"`
	ActorID    string            `json:"actorId"`
	Method     string            `json:"method"`
	Route      string            `json:"route"`
	Target     map[string]string `json:"target"`
	RequestID  string            `json:"requestId"`
	Status     *int              `json:"status,omitempty"`
	CreatedAt  time.Time         `json:"createdAt"`
	FinishedAt *time.Time        `json:"finishedAt,omitempty"`
}

func newAuditEntryResponse(e models.AuditEntry) auditEntryResponse {
	target := e.Target
	if target == nil {
		target = map[string]string{}
	}
	return auditEntryResponse{
		ID: e.ID, ActorID: e.ActorID, Method: e.Method, Route: e.Route, Target: target,
		RequestID: e.RequestID, Status: e.Status, CreatedAt: e.CreatedAt, FinishedAt: e.FinishedAt,
	}
}

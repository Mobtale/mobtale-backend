package handlers

import "github.com/Mobtale/mobtale-backend/internal/admin/models"

type auditPageResponse struct {
	Items      []auditEntryResponse `json:"items"`
	NextBefore int64                `json:"nextBefore,omitempty"`
}

func newAuditPageResponse(p models.AuditPage) auditPageResponse {
	items := make([]auditEntryResponse, 0, len(p.Entries))
	for _, e := range p.Entries {
		items = append(items, newAuditEntryResponse(e))
	}
	return auditPageResponse{Items: items, NextBefore: p.NextBefore}
}

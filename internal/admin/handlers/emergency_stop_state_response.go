package handlers

import "github.com/Mobtale/mobtale-backend/internal/admin/models"

type emergencyStopStateResponse struct {
	Active bool                   `json:"active"`
	Latest *emergencyStopResponse `json:"latest,omitempty"`
}

func newEmergencyStopStateResponse(s models.EmergencyStopState) emergencyStopStateResponse {
	res := emergencyStopStateResponse{Active: s.Active}
	if s.Latest != nil {
		latest := newEmergencyStopResponse(*s.Latest)
		res.Latest = &latest
	}
	return res
}

package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

type credentialResponse struct {
	CredentialID string     `json:"credentialId"`
	AppID        string     `json:"appId"`
	Environment  string     `json:"environment"`
	SecretPrefix string     `json:"secretPrefix"`
	CreatedAt    time.Time  `json:"createdAt"`
	RevokedAt    *time.Time `json:"revokedAt,omitempty"`
}

func newCredentialResponse(c models.APICredential) credentialResponse {
	return credentialResponse{
		CredentialID: c.ID,
		AppID:        c.AppID,
		Environment:  c.Environment,
		SecretPrefix: c.SecretPrefix,
		CreatedAt:    c.CreatedAt,
		RevokedAt:    c.RevokedAt,
	}
}

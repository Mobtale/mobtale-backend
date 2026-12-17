package handlers

import "github.com/Mobtale/mobtale-backend/internal/tenancy/models"

type partnerIdentityResponse struct {
	PublisherID  string `json:"publisherId"`
	AppID        string `json:"appId"`
	Environment  string `json:"environment"`
	CredentialID string `json:"credentialId"`
}

func newPartnerIdentityResponse(p models.PartnerIdentity) partnerIdentityResponse {
	return partnerIdentityResponse{PublisherID: p.PublisherID, AppID: p.AppID, Environment: p.Environment, CredentialID: p.CredentialID}
}

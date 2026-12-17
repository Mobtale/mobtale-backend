package handlers

import "github.com/Mobtale/mobtale-backend/internal/tenancy/models"

type issuedCredentialResponse struct {
	credentialResponse
	Secret string `json:"secret"`
}

func newIssuedCredentialResponse(issued models.IssuedCredential) issuedCredentialResponse {
	return issuedCredentialResponse{credentialResponse: newCredentialResponse(issued.Credential), Secret: issued.Secret}
}

package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/rules"
)

func (t *Tenancy) IssueAPICredential(ctx context.Context, appID, environment string) (models.IssuedCredential, error) {
	if err := rules.ValidateEnvironment(environment); err != nil {
		return models.IssuedCredential{}, err
	}
	secret := rules.NewSecret(environment)
	credential, err := repository.InsertAPICredential(ctx, t.pool, models.APICredential{
		ID:           rules.NewID(models.IDPrefixCredential),
		AppID:        appID,
		Environment:  environment,
		SecretPrefix: rules.SecretPrefix(secret, environment),
	}, rules.HashSecret(secret))
	if err != nil {
		return models.IssuedCredential{}, fmt.Errorf("issue API credential: %w", err)
	}
	return models.IssuedCredential{Credential: credential, Secret: secret}, nil
}

package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/partnerconfig/models"
	"github.com/Mobtale/mobtale-backend/internal/partnerconfig/rules"
)

// NoteSDK tells the requester's publisher when the app runs a deprecated
// SDK. It does nothing when the notice is off or the SDK is current.
func (c *PartnerConfigs) NoteSDK(ctx context.Context, requester models.Requester) error {
	if c.deprecations == nil || !rules.IsDeprecated(requester.SDKVersion, c.settings.DeprecatedBelow) {
		return nil
	}
	err := c.deprecations.SDKDeprecated(ctx, models.Deprecation{
		PublisherID:     requester.PublisherID,
		AppID:           requester.AppID,
		Environment:     requester.Environment,
		Platform:        requester.Platform,
		SDKVersion:      requester.SDKVersion.String(),
		DeprecatedBelow: c.settings.DeprecatedBelow.String(),
		MinSDKVersion:   c.settings.MinSDKVersion,
	})
	if err != nil {
		return fmt.Errorf("sdk deprecation notice: %w", err)
	}
	return nil
}

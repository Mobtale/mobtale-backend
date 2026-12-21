package app

import (
	"context"

	partnerconfigmodels "github.com/Mobtale/mobtale-backend/internal/partnerconfig/models"
)

// SDKDeprecationFanout tells every notifier in turn.
type SDKDeprecationFanout []partnerconfigmodels.DeprecationNotifier

func (f SDKDeprecationFanout) SDKDeprecated(ctx context.Context, d partnerconfigmodels.Deprecation) error {
	for _, n := range f {
		if err := n.SDKDeprecated(ctx, d); err != nil {
			return err
		}
	}
	return nil
}

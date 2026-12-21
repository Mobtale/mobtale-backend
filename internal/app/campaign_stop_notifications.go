package app

import (
	"context"
	"fmt"
	"sort"

	"github.com/jackc/pgx/v5"

	campaignmodels "github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	noticemodels "github.com/Mobtale/mobtale-backend/internal/notices/models"
	noticeservices "github.com/Mobtale/mobtale-backend/internal/notices/services"
	tenancyservices "github.com/Mobtale/mobtale-backend/internal/tenancy/services"
)

// CampaignStopNotifications tells each publisher that was showing a campaign
// that it was paused or ended, in its dashboard.
type CampaignStopNotifications struct {
	Notices *noticeservices.Notices
	Tenancy *tenancyservices.Tenancy
}

func (n CampaignStopNotifications) CampaignStopped(ctx context.Context, tx pgx.Tx, s campaignmodels.StoppedCampaign) error {
	brand, err := n.Tenancy.GetBrand(ctx, s.BrandID)
	if err != nil {
		return fmt.Errorf("find stopped campaign's brand: %w", err)
	}
	title := fmt.Sprintf("%s paused a campaign", brand.Name)
	if s.Status == campaignmodels.StatusEnded {
		title = fmt.Sprintf("A %s campaign ended", brand.Name)
	}
	publisherIDs := make([]string, 0, len(s.PlacementsByPublisher))
	for publisherID := range s.PlacementsByPublisher {
		publisherIDs = append(publisherIDs, publisherID)
	}
	sort.Strings(publisherIDs)
	for _, publisherID := range publisherIDs {
		err := n.Notices.Notify(ctx, tx, noticemodels.NewNotification{
			Owner:     noticemodels.Owner{Kind: noticemodels.OwnerPublisher, ID: publisherID},
			Kind:      noticemodels.KindCampaignStopped,
			Title:     title,
			Body:      placementsBody(len(s.PlacementsByPublisher[publisherID])),
			Link:      "/publisher/campaigns?phase=" + s.Status,
			DedupeKey: fmt.Sprintf("%s:%s:%s:%d", noticemodels.KindCampaignStopped, s.CampaignID, publisherID, s.At.UnixMicro()),
		}, s.At)
		if err != nil {
			return err
		}
	}
	return nil
}

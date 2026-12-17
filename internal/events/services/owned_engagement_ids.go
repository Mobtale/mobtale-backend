package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

// ownedEngagementIDs checks each distinct engagementId once and keeps those
// that name an engagement this user started. Others are left out, so their
// events keep the engagementId as sent but are not linked.
func (s *Events) ownedEngagementIDs(ctx context.Context, r models.Requester, events []models.Event, kept []int) (map[string]string, error) {
	ids := map[string]string{}
	if s.engagements == nil {
		return ids, nil
	}
	checked := map[string]bool{}
	for _, i := range kept {
		id := events[i].EngagementID
		if id == "" || checked[id] {
			continue
		}
		checked[id] = true
		owner, found, err := s.engagements.EngagementOwner(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("check engagement: %w", err)
		}
		if found && owner == r.PartnerUserID {
			ids[id] = id
		}
	}
	return ids, nil
}

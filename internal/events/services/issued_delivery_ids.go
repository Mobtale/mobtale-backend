package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

// issuedDeliveryIDs checks each distinct deliveryId once and maps those
// issued to this user to their delivery's id. Others are left out, so their
// events are kept without a link.
func (s *Events) issuedDeliveryIDs(ctx context.Context, r models.Requester, events []models.Event, kept []int) (map[string]string, error) {
	ids := map[string]string{}
	checked := map[string]bool{}
	for _, i := range kept {
		token := events[i].DeliveryToken
		if token == "" || checked[token] {
			continue
		}
		checked[token] = true
		id, issued, err := s.deliveries.IssuedDeliveryID(ctx, token, r)
		if err != nil {
			return nil, fmt.Errorf("check delivery: %w", err)
		}
		if issued {
			ids[token] = id
		}
	}
	return ids, nil
}

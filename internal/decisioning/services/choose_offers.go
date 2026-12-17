package services

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/repository"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/rules"
)

// chooseOffers ranks what the user may be offered, inside the decision's
// transaction. Campaigns they have completed as often as allowed today are
// left out. An open delivery is offered again as it is. For a live session,
// any other campaign needs room in its budget once open deliveries' holds
// are set aside, and must be on pace; budget locks keep two requests from
// promising the same money. A sandbox session holds nothing and is not
// paced, so testing never moves a live campaign.
func (s *Decisioning) chooseOffers(ctx context.Context, tx pgx.Tx, r models.Requester, placementID string, candidates []models.Candidate, dayStart, now time.Time) ([]models.Offer, error) {
	completedByCampaign, err := repository.CompletionsByCampaignSince(ctx, tx, r.PartnerUserID, dayStart)
	if err != nil {
		return nil, fmt.Errorf("count completions per campaign: %w", err)
	}
	open, err := repository.FindOpenDeliveries(ctx, tx, r.PartnerUserID, placementID, now)
	if err != nil {
		return nil, fmt.Errorf("find open deliveries: %w", err)
	}

	uncapped := make([]models.Candidate, 0, len(candidates))
	var needHold []string
	for _, c := range candidates {
		if rules.HasReachedCap(completedByCampaign[c.CampaignID], s.settings.UserCampaignDailyCompletionCap) {
			continue
		}
		uncapped = append(uncapped, c)
		if _, ok := open[c.CampaignID]; !ok && r.Environment == models.EnvironmentLive {
			needHold = append(needHold, c.CampaignID)
		}
	}
	slices.Sort(needHold)
	for _, id := range needHold {
		if err := repository.LockCampaignBudget(ctx, tx, id); err != nil {
			return nil, fmt.Errorf("lock campaign budget: %w", err)
		}
	}
	held, err := repository.HeldPaiseByCampaign(ctx, tx, needHold, now)
	if err != nil {
		return nil, fmt.Errorf("read held budget: %w", err)
	}

	offers := make([]models.Offer, 0, len(uncapped))
	for _, c := range uncapped {
		if d, ok := open[c.CampaignID]; ok {
			offers = append(offers, models.Offer{Candidate: c, Open: &d})
			continue
		}
		if r.Environment == models.EnvironmentLive &&
			!(rules.FitsBudget(c, held[c.CampaignID]) && rules.IsOnPace(c, held[c.CampaignID], now, s.settings.DayLocation, s.settings.PacingSlackBasisPoints)) {
			continue
		}
		offers = append(offers, models.Offer{Candidate: c})
	}
	return rules.RankOffers(offers), nil
}

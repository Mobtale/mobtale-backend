package services

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/repository"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

func (s *Campaigns) CreateCampaign(ctx context.Context, input models.NewCampaign) (models.Campaign, error) {
	campaign, err := s.validNewCampaign(input)
	if err != nil {
		return models.Campaign{}, err
	}
	gigTypes, err := s.placements.PlacementGigTypes(ctx, campaign.PlacementIDs)
	if err != nil {
		return models.Campaign{}, fmt.Errorf("look up placements: %w", err)
	}
	if err := rules.CheckPlacementsAcceptGigType(campaign.PlacementIDs, gigTypes, campaign.GigType); err != nil {
		return models.Campaign{}, err
	}
	// The budget account is made first so the campaign row can point at it.
	// If the insert then fails, an empty ledger account is left behind, which
	// holds no money and is harmless.
	budget, err := s.ledger.EnsureAccount(ctx, ledgermodels.AccountCampaignBudget, campaign.ID, "", false)
	if err != nil {
		return models.Campaign{}, fmt.Errorf("create campaign budget account: %w", err)
	}
	campaign.BudgetAccountID = budget.ID

	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := repository.InsertCampaign(ctx, tx, campaign); err != nil {
			return err
		}
		return repository.InsertCampaignPlacements(ctx, tx, campaign.ID, campaign.PlacementIDs)
	})
	if err != nil {
		return models.Campaign{}, fmt.Errorf("create campaign: %w", err)
	}
	return s.GetCampaign(ctx, campaign.ID)
}

func (s *Campaigns) validNewCampaign(input models.NewCampaign) (models.Campaign, error) {
	name, err := rules.CleanName(input.Name)
	if err != nil {
		return models.Campaign{}, err
	}
	if err := rules.ValidateGigType(input.GigType); err != nil {
		return models.Campaign{}, err
	}
	if err := rules.ValidatePricing(input.PricePaise, input.RewardCredits, s.settings.CreditValuePaise); err != nil {
		return models.Campaign{}, err
	}
	if err := rules.ValidateDailyBudget(input.DailyBudgetPaise, input.PricePaise); err != nil {
		return models.Campaign{}, err
	}
	if err := rules.ValidateSchedule(input.StartsAt, input.EndsAt, time.Now()); err != nil {
		return models.Campaign{}, err
	}
	placementIDs, err := rules.CleanPlacementIDs(input.PlacementIDs)
	if err != nil {
		return models.Campaign{}, err
	}
	if err := rules.ValidateCreative(input.Creative); err != nil {
		return models.Campaign{}, err
	}
	poll, err := rules.BuildPoll(input.Poll)
	if err != nil {
		return models.Campaign{}, err
	}
	return models.Campaign{
		ID:               rules.NewID(models.IDPrefixCampaign),
		BrandID:          input.BrandID,
		Name:             name,
		GigType:          input.GigType,
		Status:           models.StatusDraft,
		PricePaise:       input.PricePaise,
		RewardCredits:    input.RewardCredits,
		DailyBudgetPaise: input.DailyBudgetPaise,
		StartsAt:         input.StartsAt,
		EndsAt:           input.EndsAt,
		PlacementIDs:     placementIDs,
		Creative:         input.Creative,
		Poll:             poll,
	}, nil
}

package models

import "errors"

var (
	ErrInvalidName        = errors.New("campaigns: name must be 1 to 120 characters")
	ErrInvalidGigType     = errors.New("campaigns: gig type must be video_poll")
	ErrInvalidPricing     = errors.New("campaigns: price and reward must be above 0, and the reward's value below the price")
	ErrInvalidSchedule    = errors.New("campaigns: startsAt is required, and endsAt must be after startsAt and in the future")
	ErrInvalidPlacements  = errors.New("campaigns: placementIds must hold 1 to 50 ids")
	ErrInvalidCreative    = errors.New("campaigns: creative needs a positive duration, an https thumbnail and 1 to 5 https renditions with distinct positive heights")
	ErrInvalidPoll        = errors.New("campaigns: poll needs a question of 1 to 200 characters, 2 to 6 distinct option labels of 1 to 80 characters, and a time limit of 1 to 300 seconds if set")
	ErrInvalidFunding     = errors.New("campaigns: amountPaise must be above 0 and idempotencyKey 1 to 128 characters")
	ErrBrandNotFound      = errors.New("campaigns: brand not found")
	ErrPlacementNotFound  = errors.New("campaigns: placement not found")
	ErrCampaignNotFound   = errors.New("campaigns: campaign not found")
	ErrStatusConflict     = errors.New("campaigns: the campaign's status does not allow this")
	ErrBudgetTooLow       = errors.New("campaigns: budget is below the price of one engagement; fund the campaign first")
	ErrFundingKeyReused   = errors.New("campaigns: idempotencyKey was already used with a different amount")
	ErrUnknownAction      = errors.New("campaigns: unknown lifecycle action")
	ErrInvalidDailyBudget = errors.New("campaigns: dailyBudgetPaise must be at least the price of one engagement")
	ErrPlacementGigType   = errors.New("campaigns: a placement does not accept this campaign's gig type")
	ErrInvalidLimit       = errors.New("campaigns: limit must be a whole number of 1 or more")
	ErrInvalidListFilter  = errors.New("campaigns: status must be draft, active, paused or ended, and the cursor must come from a previous page")
	ErrInvalidPhase       = errors.New("campaigns: phase must be upcoming, running, paused or ended")
)

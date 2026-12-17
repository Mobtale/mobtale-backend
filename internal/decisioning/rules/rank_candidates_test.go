package rules_test

import (
	"math"
	"slices"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/rules"
)

func TestRankCandidates(t *testing.T) {
	in := []models.Candidate{
		{CampaignID: "cmp_b", PricePaise: 1000, DailyBudgetPaise: paise(10_000), SpentTodayPaise: 5_000},
		{CampaignID: "cmp_low", PricePaise: 500},
		{CampaignID: "cmp_a", PricePaise: 1000, DailyBudgetPaise: paise(10_000), SpentTodayPaise: 5_000},
		{CampaignID: "cmp_fresh", PricePaise: 1000, DailyBudgetPaise: paise(100_000), SpentTodayPaise: 1_000},
		{CampaignID: "cmp_top", PricePaise: 2000, DailyBudgetPaise: paise(10_000), SpentTodayPaise: 9_000},
		{CampaignID: "cmp_uncapped", PricePaise: 1000, SpentTodayPaise: 80_000},
	}
	original := slices.Clone(in)
	var got []string
	for _, c := range rules.RankCandidates(in) {
		got = append(got, c.CampaignID)
	}
	want := []string{"cmp_top", "cmp_uncapped", "cmp_fresh", "cmp_a", "cmp_b", "cmp_low"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if !slices.EqualFunc(in, original, func(a, b models.Candidate) bool { return a.CampaignID == b.CampaignID }) {
		t.Fatal("ranking changed the caller's slice")
	}
}

func TestRankCandidatesHandlesHugeBudgets(t *testing.T) {
	in := []models.Candidate{
		{CampaignID: "cmp_more", PricePaise: 1, DailyBudgetPaise: paise(math.MaxInt64), SpentTodayPaise: math.MaxInt64 / 2},
		{CampaignID: "cmp_less", PricePaise: 1, DailyBudgetPaise: paise(math.MaxInt64 - 1), SpentTodayPaise: math.MaxInt64 / 4},
	}
	if got := rules.RankCandidates(in)[0].CampaignID; got != "cmp_less" {
		t.Fatalf("got %s first, want the one that spent less of its day", got)
	}
}

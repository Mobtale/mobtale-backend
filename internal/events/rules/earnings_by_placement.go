package rules

import (
	"sort"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

// EarningsByPlacement adds up rows per app and placement, highest earned first.
func EarningsByPlacement(rows []models.DailyEarnings) []models.PlacementEarnings {
	index := map[string]int{}
	placements := []models.PlacementEarnings{}
	for _, row := range rows {
		key := row.AppID + "|" + row.PlacementID
		i, seen := index[key]
		if !seen {
			i = len(placements)
			index[key] = i
			placements = append(placements, models.PlacementEarnings{AppID: row.AppID, AppName: row.AppName, PlacementID: row.PlacementID, PlacementName: row.PlacementName})
		}
		addEarnings(&placements[i].Counts, row.Counts)
	}
	sort.SliceStable(placements, func(a, b int) bool {
		return placements[a].Counts.EarnedPaise > placements[b].Counts.EarnedPaise
	})
	return placements
}

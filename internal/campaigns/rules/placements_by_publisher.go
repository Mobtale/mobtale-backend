package rules

import "sort"

// PlacementsByPublisher groups placements under the publisher that owns
// each, sorted so notices are written in a steady order. Placements with no
// known publisher are left out.
func PlacementsByPublisher(placementIDs []string, publisherOf map[string]string) map[string][]string {
	grouped := make(map[string][]string)
	for _, id := range placementIDs {
		if publisherID, ok := publisherOf[id]; ok {
			grouped[publisherID] = append(grouped[publisherID], id)
		}
	}
	for _, ids := range grouped {
		sort.Strings(ids)
	}
	return grouped
}

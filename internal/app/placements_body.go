package app

import "fmt"

func placementsBody(count int) string {
	if count == 1 {
		return "It no longer shows in 1 of your placements."
	}
	return fmt.Sprintf("It no longer shows in %d of your placements.", count)
}

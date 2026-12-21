package rules

// PerUnitPaise is totalPaise for every perUnits units, rounded to the nearest
// paisa with halves up: per verified engagement with perUnits 1, per thousand
// impressions with 1000. It reports false when there are no units.
func PerUnitPaise(totalPaise, units, perUnits int64) (int64, bool) {
	if units <= 0 {
		return 0, false
	}
	return (totalPaise*perUnits + units/2) / units, true
}

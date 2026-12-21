package services

const defaultDayZone = "UTC"

func (s *Sessions) dayZone() string {
	if s.settings.DayZone == "" {
		return defaultDayZone
	}
	return s.settings.DayZone
}

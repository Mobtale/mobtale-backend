package services

import "time"

func (s *Events) RecentWindow() time.Duration {
	return s.settings.IntegrationRecentWindow
}

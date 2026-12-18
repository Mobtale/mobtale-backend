package rules

import "github.com/Mobtale/mobtale-backend/internal/events/models"

// ShowsMoney reports whether v may see what brands paid: a brand and a super
// admin may, a publisher may not.
func ShowsMoney(v models.Viewer) bool {
	return v.PublisherID == ""
}

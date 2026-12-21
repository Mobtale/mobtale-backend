package rules

import (
	"strings"
	"unicode/utf8"

	"github.com/Mobtale/mobtale-backend/internal/notices/models"
)

// CleanAnnouncement trims the title and body and checks every field.
func CleanAnnouncement(a models.NewAnnouncement) (models.NewAnnouncement, error) {
	cleaned := models.NewAnnouncement{
		Audience: a.Audience,
		Title:    strings.TrimSpace(a.Title),
		Body:     strings.TrimSpace(a.Body),
	}
	titleRunes, bodyRunes := utf8.RuneCountInString(cleaned.Title), utf8.RuneCountInString(cleaned.Body)
	if !IsAudience(cleaned.Audience) || titleRunes == 0 || titleRunes > models.TitleMaxRunes || bodyRunes == 0 || bodyRunes > models.BodyMaxRunes {
		return models.NewAnnouncement{}, models.ErrInvalidAnnouncement
	}
	return cleaned, nil
}

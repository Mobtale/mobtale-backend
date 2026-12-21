package rules

import (
	"strings"
	"unicode/utf8"

	"github.com/Mobtale/mobtale-backend/internal/support/models"
)

// CleanTicket trims the subject and first message and checks every field.
func CleanTicket(t models.NewTicket) (models.NewTicket, error) {
	subject := strings.TrimSpace(t.Subject)
	if runes := utf8.RuneCountInString(subject); runes == 0 || runes > models.SubjectMaxRunes || !IsTopic(t.Topic) {
		return models.NewTicket{}, models.ErrInvalidTicket
	}
	body, err := CleanBody(t.Body)
	if err != nil {
		return models.NewTicket{}, models.ErrInvalidTicket
	}
	return models.NewTicket{Subject: subject, Topic: t.Topic, Body: body}, nil
}

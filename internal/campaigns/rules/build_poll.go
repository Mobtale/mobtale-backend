package rules

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

const (
	maxQuestionRunes    = 200
	minPollOptions      = 2
	maxPollOptions      = 6
	maxOptionLabelRunes = 80
	maxTimeLimitSeconds = 300
	pollOptionIDPrefix  = "opt_"
)

// Option ids are assigned by position (opt_1, opt_2, ...) so answers stay
// comparable across users of the same campaign.
func BuildPoll(input models.PollInput) (models.Poll, error) {
	question := strings.TrimSpace(input.Question)
	if question == "" || utf8.RuneCountInString(question) > maxQuestionRunes {
		return models.Poll{}, models.ErrInvalidPoll
	}
	if len(input.OptionLabels) < minPollOptions || len(input.OptionLabels) > maxPollOptions {
		return models.Poll{}, models.ErrInvalidPoll
	}
	if limit := input.TimeLimitSeconds; limit != nil && (*limit < 1 || *limit > maxTimeLimitSeconds) {
		return models.Poll{}, models.ErrInvalidPoll
	}
	seen := make(map[string]bool, len(input.OptionLabels))
	options := make([]models.PollOption, 0, len(input.OptionLabels))
	for i, raw := range input.OptionLabels {
		label := strings.TrimSpace(raw)
		key := strings.ToLower(label)
		if label == "" || utf8.RuneCountInString(label) > maxOptionLabelRunes || seen[key] {
			return models.Poll{}, models.ErrInvalidPoll
		}
		seen[key] = true
		options = append(options, models.PollOption{ID: pollOptionIDPrefix + strconv.Itoa(i+1), Label: label})
	}
	return models.Poll{Question: question, Options: options, TimeLimitSeconds: input.TimeLimitSeconds}, nil
}

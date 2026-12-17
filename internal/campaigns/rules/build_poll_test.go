package rules_test

import (
	"strings"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func TestBuildPollAssignsOptionIDsInOrder(t *testing.T) {
	limit := 30
	poll, err := rules.BuildPoll(models.PollInput{Question: " Which flavour? ", OptionLabels: []string{"Mango", " Lime "}, TimeLimitSeconds: &limit})
	if err != nil {
		t.Fatal(err)
	}
	want := []models.PollOption{{ID: "opt_1", Label: "Mango"}, {ID: "opt_2", Label: "Lime"}}
	if poll.Question != "Which flavour?" || len(poll.Options) != 2 || poll.Options[0] != want[0] || poll.Options[1] != want[1] || *poll.TimeLimitSeconds != 30 {
		t.Fatalf("poll = %+v", poll)
	}
}

func TestBuildPollRejectsBadPolls(t *testing.T) {
	zero, tooLong := 0, 301
	cases := map[string]models.PollInput{
		"no question":           {Question: " ", OptionLabels: []string{"a", "b"}},
		"question too long":     {Question: strings.Repeat("q", 201), OptionLabels: []string{"a", "b"}},
		"one option":            {Question: "q", OptionLabels: []string{"a"}},
		"seven options":         {Question: "q", OptionLabels: []string{"a", "b", "c", "d", "e", "f", "g"}},
		"blank option":          {Question: "q", OptionLabels: []string{"a", " "}},
		"same option twice":     {Question: "q", OptionLabels: []string{"Yes", "yes "}},
		"option too long":       {Question: "q", OptionLabels: []string{"a", strings.Repeat("o", 81)}},
		"zero time limit":       {Question: "q", OptionLabels: []string{"a", "b"}, TimeLimitSeconds: &zero},
		"time limit over 5 min": {Question: "q", OptionLabels: []string{"a", "b"}, TimeLimitSeconds: &tooLong},
	}
	for name, input := range cases {
		_, err := rules.BuildPoll(input)
		wantErr(t, name, err, models.ErrInvalidPoll)
	}
}

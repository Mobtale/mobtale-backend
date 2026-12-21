package handlers

import "github.com/Mobtale/mobtale-backend/internal/events/models"

type audienceTotalsBody struct {
	UsersReached  int64 `json:"usersReached"`
	UsersStarted  int64 `json:"usersStarted"`
	UsersVerified int64 `json:"usersVerified"`
	RepeatUsers   int64 `json:"repeatUsers"`
	Verified      int64 `json:"verified"`
	ActiveUsers   int64 `json:"activeUsers"`
}

type audienceDayBody struct {
	Day           string `json:"day"`
	UsersReached  int64  `json:"usersReached"`
	UsersVerified int64  `json:"usersVerified"`
	ActiveUsers   int64  `json:"activeUsers"`
}

type audienceResponse struct {
	From   string             `json:"from"`
	To     string             `json:"to"`
	Totals audienceTotalsBody `json:"totals"`
	Days   []audienceDayBody  `json:"days"`
}

func newAudienceResponse(report models.AudienceReport) audienceResponse {
	days := make([]audienceDayBody, 0, len(report.Days))
	for _, d := range report.Days {
		days = append(days, audienceDayBody{Day: d.Day.Format(summaryDateLayout), UsersReached: d.UsersReached, UsersVerified: d.UsersVerified, ActiveUsers: d.ActiveUsers})
	}
	t := report.Totals
	return audienceResponse{
		From: report.Filter.From.Format(summaryDateLayout), To: report.Filter.To.Format(summaryDateLayout),
		Totals: audienceTotalsBody{UsersReached: t.UsersReached, UsersStarted: t.UsersStarted, UsersVerified: t.UsersVerified, RepeatUsers: t.RepeatUsers, Verified: t.Verified, ActiveUsers: t.ActiveUsers},
		Days:   days,
	}
}

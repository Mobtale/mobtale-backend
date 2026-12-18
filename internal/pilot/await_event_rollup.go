package pilot

import (
	"context"
	"net/http"
	"net/url"
)

// AwaitEventRollup waits until the worker has rolled the gig's events into
// the admin report. Days are counted in the business time zone, so the
// window takes in yesterday in case the run crosses midnight there.
func (r *Run) AwaitEventRollup(ctx context.Context) error {
	today := r.now().In(r.dayLocation)
	query := url.Values{
		"from":       {today.AddDate(0, 0, -1).Format("2006-01-02")},
		"to":         {today.Format("2006-01-02")},
		"campaignId": {r.campaignID},
	}
	path := "/v1/admin/reports/events?" + query.Encode()
	return pollUntil(ctx, r.settings.PollInterval, r.settings.WaitTimeout, "event rollup", func(ctx context.Context) (bool, error) {
		var report struct {
			Rows []struct {
				Name   string `json:"name"`
				Events int64  `json:"events"`
			} `json:"rows"`
		}
		if err := r.admin(ctx, http.MethodGet, path, nil, http.StatusOK, &report); err != nil {
			return false, err
		}
		seen := map[string]bool{}
		for _, row := range report.Rows {
			seen[row.Name] = row.Events > 0
		}
		return seen["gig_impression"] && seen["gig_completed"], nil
	})
}

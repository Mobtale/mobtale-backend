package handlers

import (
	"encoding/csv"
	"io"
	"strconv"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

// summariesCSVHeader names the export's columns, in the order of the JSON
// report's fields.
var summariesCSVHeader = []string{"day", "publisherId", "appId", "environment", "campaignId", "name", "events", "users", "sessions"}

// writeSummariesCSV writes the header and one line per summary. Every value
// is a server-made id, a known event name, a date or a count, so no cell can
// start a spreadsheet formula.
func writeSummariesCSV(out io.Writer, summaries []models.DailySummary) error {
	w := csv.NewWriter(out)
	if err := w.Write(summariesCSVHeader); err != nil {
		return err
	}
	for _, s := range summaries {
		if err := w.Write([]string{
			s.Day.Format(summaryDateLayout), s.PublisherID, s.AppID, s.Environment, s.CampaignID, s.Name,
			strconv.FormatInt(s.Events, 10), strconv.FormatInt(s.Users, 10), strconv.FormatInt(s.Sessions, 10),
		}); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

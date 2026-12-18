package services_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

// poolEngagements reads engagement owners straight from the table, as
// verification does, so events tests need not build verification.
type poolEngagements struct {
	pool *pgxpool.Pool
}

func (p poolEngagements) EngagementOwner(ctx context.Context, id string) (string, bool, error) {
	var owner string
	err := p.pool.QueryRow(ctx, `SELECT partner_user_id FROM engagements WHERE id = $1`, id).Scan(&owner)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return owner, err == nil, err
}

func TestIngestBatchLinksOnlyTheUsersOwnEngagements(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	token := f.mustDeliveryToken(t, f.requester)
	deliveryID, _, _ := strings.Cut(token, ".")
	engagementID := "eng_" + strings.TrimPrefix(deliveryID, "dlv_")
	if _, err := f.pool.Exec(ctx, `
		INSERT INTO engagements (id, delivery_id, campaign_id, partner_user_id, publisher_id, app_id, environment,
		                         device_id_hash, price_paise, reward_credits, started_at, start_token_expires_at)
		SELECT $1, id, campaign_id, partner_user_id, publisher_id, app_id, environment, 'hash',
		       price_paise, reward_credits, now(), now() + interval '1 day'
		FROM deliveries WHERE id = $2`, engagementID, deliveryID); err != nil {
		t.Fatal(err)
	}
	events := f.events(nil)

	own := event(1, models.EventGigOpened)
	own.EngagementID = engagementID
	unknown := event(2, models.EventGigOpened)
	unknown.EngagementID = "eng-made-up"
	if _, err := events.IngestBatch(ctx, f.requester, []models.Event{own, unknown}); err != nil {
		t.Fatal(err)
	}
	other := f.mustRequester(t, "user-2")
	theirs := event(1, models.EventGigOpened)
	theirs.EngagementID = engagementID
	if _, err := events.IngestBatch(ctx, other, []models.Event{theirs}); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		session  string
		sequence int
		want     string
	}{
		{f.requester.SessionID, 1, engagementID},
		{f.requester.SessionID, 2, ""},
		{other.SessionID, 1, ""},
	}
	for _, tc := range cases {
		var linked, sent string
		err := f.pool.QueryRow(ctx, `SELECT coalesce(engagement_id, ''), sdk_engagement_id FROM sdk_events WHERE session_id = $1 AND sequence = $2`,
			tc.session, tc.sequence).Scan(&linked, &sent)
		if err != nil || linked != tc.want || sent == "" {
			t.Errorf("sequence %d: linked %q (sent %q), %v; want %q", tc.sequence, linked, sent, err, tc.want)
		}
	}
}

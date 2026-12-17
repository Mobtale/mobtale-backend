package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

const insertEventsSQL = `
	INSERT INTO sdk_events (
		id, session_id, sequence, sdk_event_id, partner_user_id, publisher_id, app_id, environment,
		name, occurred_at, delivery_id, sdk_engagement_id, engagement_id, properties, sdk_version, platform)
	SELECT e.id, $1, e.sequence, e.sdk_event_id, $2, $3, $4, $5,
	       e.name, e.occurred_at, NULLIF(e.delivery_id, ''), NULLIF(e.engagement_id, ''), NULLIF(e.linked_engagement_id, ''), e.properties::jsonb, $6, $7
	FROM unnest($8::text[], $9::bigint[], $10::text[], $11::text[], $12::timestamptz[], $13::text[], $14::text[], $15::text[], $16::text[])
	     AS e(id, sequence, sdk_event_id, name, occurred_at, delivery_id, engagement_id, properties, linked_engagement_id)
	ON CONFLICT (session_id, sequence) DO NOTHING`

// InsertEvents stores the session's events in one statement and returns how
// many were new. An event whose sequence the session already sent is skipped.
func InsertEvents(ctx context.Context, q Querier, r models.Requester, records []models.EventRecord) (int, error) {
	n := len(records)
	ids, sdkEventIDs, names := make([]string, n), make([]string, n), make([]string, n)
	deliveryIDs, engagementIDs, properties, linked := make([]string, n), make([]string, n), make([]string, n), make([]string, n)
	sequences, occurredAt := make([]int64, n), make([]time.Time, n)
	for i, e := range records {
		ids[i], sequences[i], sdkEventIDs[i], names[i], occurredAt[i] = e.ID, e.Sequence, e.SDKEventID, e.Name, e.OccurredAt
		deliveryIDs[i], engagementIDs[i], properties[i] = e.DeliveryID, e.EngagementID, string(e.PropertiesJSON)
		linked[i] = e.LinkedEngagementID
	}
	tag, err := q.Exec(ctx, insertEventsSQL, r.SessionID, r.PartnerUserID, r.PublisherID, r.AppID, r.Environment,
		r.SDKVersion, r.Platform, ids, sequences, sdkEventIDs, names, occurredAt, deliveryIDs, engagementIDs, properties, linked)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

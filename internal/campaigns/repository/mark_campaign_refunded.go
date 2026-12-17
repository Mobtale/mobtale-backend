package repository

import "context"

const markCampaignRefundedSQL = `
	UPDATE campaigns
	SET refunded_at = now(), updated_at = now()
	WHERE id = $1 AND refunded_at IS NULL`

func MarkCampaignRefunded(ctx context.Context, q Querier, id string) error {
	_, err := q.Exec(ctx, markCampaignRefundedSQL, id)
	return err
}

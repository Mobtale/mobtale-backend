package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/session/services"
	tenancymodels "github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

func TestADailyUserIsRecordedOncePerDayAndAgesOut(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()
	partner := mustPartner(t, pool, tenancymodels.EnvironmentSandbox)
	settings := testSettings(time.Minute)
	settings.DailyUsersRetention = 48 * time.Hour
	sessions := services.NewSessions(pool, settings)
	for _, ref := range []string{"daily-a", "daily-a", "daily-b"} {
		if _, err := sessions.CreateSession(ctx, partner, ref); err != nil {
			t.Fatal(err)
		}
	}
	count := func() int {
		t.Helper()
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM sdk_daily_users WHERE app_id = $1`, partner.AppID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := count(); n != 2 {
		t.Fatalf("%d daily rows for two users, want 2", n)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO sdk_daily_users (day, app_id, environment, partner_user_id, publisher_id)
		SELECT day - 10, app_id, environment, partner_user_id, publisher_id FROM sdk_daily_users WHERE app_id = $1`, partner.AppID); err != nil {
		t.Fatal(err)
	}
	if _, err := sessions.DeleteOldDailyUsers(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if n := count(); n != 2 {
		t.Fatalf("%d daily rows after the clean-up, want today's 2", n)
	}
}

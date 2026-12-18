package handlers_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/admin/handlers"
	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/services"
)

const testBootstrapToken = "handlers-test-bootstrap-token"

// unreachableDashboard has a pool that can never connect, so every write to
// the audit log fails. The bootstrap token signs in without the database.
func unreachableDashboard(t *testing.T) *handlers.Dashboard {
	t.Helper()
	cfg, err := pgxpool.ParseConfig("postgres://nobody@127.0.0.1:1/none?sslmode=disable&connect_timeout=1")
	if err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	admin := services.NewAdmin(pool, models.Settings{BootstrapToken: testBootstrapToken, PageSizeDefault: 20, PageSizeMax: 100})
	return handlers.NewDashboard(admin, slog.New(slog.NewTextHandler(io.Discard, nil)), 1024)
}

func serve(t *testing.T, d *handlers.Dashboard, method, token string, ran *bool) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	mux.Handle(method+" /v1/admin/campaigns/{campaignId}/approve", d.Require([]string{models.RoleSuperAdmin}, func(w http.ResponseWriter, r *http.Request) {
		*ran = true
		if actor, ok := handlers.ActorFrom(r.Context()); !ok || actor.ID != models.BootstrapActorID {
			t.Errorf("actor %+v, %v", actor, ok)
		}
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(method, "/v1/admin/campaigns/cmp_1/approve", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req.WithContext(ctx))
	return rec
}

func TestChangeIsRefusedWhenTheAuditLogCannotBeWritten(t *testing.T) {
	d := unreachableDashboard(t)
	ran := false
	rec := serve(t, d, http.MethodPost, testBootstrapToken, &ran)
	var body struct {
		Code      string `json:"code"`
		Retryable bool   `json:"retryable"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if rec.Code != http.StatusServiceUnavailable || body.Code != "AUDIT_UNAVAILABLE" || !body.Retryable {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
	if ran {
		t.Fatal("the change ran without an audit entry")
	}
}

func TestReadsNeedNoAuditEntry(t *testing.T) {
	d := unreachableDashboard(t)
	ran := false
	if rec := serve(t, d, http.MethodGet, testBootstrapToken, &ran); rec.Code != http.StatusOK || !ran {
		t.Fatalf("got %d, ran %v", rec.Code, ran)
	}
}

func TestBadTokenNeverReachesTheHandler(t *testing.T) {
	d := unreachableDashboard(t)
	ran := false
	if rec := serve(t, d, http.MethodPost, "wrong", &ran); rec.Code != http.StatusUnauthorized || ran {
		t.Fatalf("got %d, ran %v", rec.Code, ran)
	}
}

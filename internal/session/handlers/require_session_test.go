package handlers_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	"github.com/Mobtale/mobtale-backend/internal/platform/db"
	"github.com/Mobtale/mobtale-backend/internal/session/handlers"
	"github.com/Mobtale/mobtale-backend/internal/session/models"
	"github.com/Mobtale/mobtale-backend/internal/session/services"
	tenancymodels "github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	tenancyservices "github.com/Mobtale/mobtale-backend/internal/tenancy/services"
)

func TestRequireSession(t *testing.T) {
	url := os.Getenv("MOBTALE_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("MOBTALE_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, config.Database{URL: url, MaxConns: 5, MaxConnIdleTime: time.Minute, PingTimeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}

	tenancy := tenancyservices.NewTenancy(pool, tenancymodels.Settings{PageSizeDefault: 20, PageSizeMax: 100})
	publisher, err := tenancy.CreatePublisher(ctx, "Middleware Publisher")
	if err != nil {
		t.Fatal(err)
	}
	app, err := tenancy.CreateApp(ctx, publisher.ID, "Middleware App", tenancymodels.PlatformWeb)
	if err != nil {
		t.Fatal(err)
	}
	cred, err := tenancy.IssueAPICredential(ctx, app.ID, tenancymodels.EnvironmentSandbox)
	if err != nil {
		t.Fatal(err)
	}
	sessions := services.NewSessions(pool, models.Settings{TTL: time.Minute, RateWindow: time.Minute, PerAppLimit: 100, PerUserLimit: 100})
	issued, err := sessions.CreateSession(ctx, models.Partner{
		PublisherID: publisher.ID, AppID: app.ID, CredentialID: cred.Credential.ID, Environment: tenancymodels.EnvironmentSandbox,
	}, "user-7")
	if err != nil {
		t.Fatal(err)
	}

	h := handlers.NewSessions(sessions, slog.New(slog.NewTextHandler(io.Discard, nil)), 1<<10, nil)
	guarded := h.RequireSession(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, ok := handlers.SessionFrom(r.Context())
		if !ok {
			t.Error("no session in context")
		}
		_ = json.NewEncoder(w).Encode(session)
	}))
	call := func(token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/sdk-only", nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		guarded.ServeHTTP(rec, req)
		return rec
	}

	ok := call(issued.Token)
	var got models.SessionIdentity
	if err := json.Unmarshal(ok.Body.Bytes(), &got); err != nil || ok.Code != http.StatusOK {
		t.Fatalf("valid token: %d %s", ok.Code, ok.Body)
	}
	if got.SessionID != issued.SessionID || got.PublisherID != publisher.ID || got.AppID != app.ID {
		t.Fatalf("identity = %+v", got)
	}

	for _, token := range []string{"", "mtk_unknown", cred.Secret} {
		rec := call(token)
		var body struct {
			Code      string `json:"code"`
			Retryable bool   `json:"retryable"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if rec.Code != http.StatusUnauthorized || body.Code != "SESSION_EXPIRED" || !body.Retryable {
			t.Errorf("token %q: %d %s, want 401 SESSION_EXPIRED retryable", token, rec.Code, rec.Body)
		}
	}
}

package services_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/models"
	"github.com/Mobtale/mobtale-backend/internal/webhooks/services"
)

func TestSetEndpointRefusesPrivateAddresses(t *testing.T) {
	settings := testSettings()
	settings.AllowPrivateAddresses = false
	w, pool := newTestWebhooks(t, services.NewHTTPSender(false), settings)
	ctx := context.Background()
	publisherID := mustPublisher(t, pool)
	for _, url := range []string{
		"http://localhost:9000/hook", "http://127.0.0.1/hook", "https://169.254.169.254/latest/meta-data",
		"https://10.0.0.1:8443/hook", "https://[::1]/hook", "https://metadata.google.internal/hook", "https://intranet/hook",
	} {
		if _, err := w.SetEndpoint(ctx, publisherID, "live", url, time.Now()); !errors.Is(err, models.ErrPrivateURL) {
			t.Errorf("%s: %v, want ErrPrivateURL", url, err)
		}
	}
	if _, err := w.SetEndpoint(ctx, publisherID, "live", "https://hooks.partner.example/mobtale", time.Now()); err != nil {
		t.Errorf("a public name: %v", err)
	}
}

// A public-looking name can resolve to a private address, so the sender
// checks the address it connects to, not only the URL.
func TestSenderRefusesToConnectToPrivateAddresses(t *testing.T) {
	p := newPartner(t, http.StatusOK)
	_, err := services.NewHTTPSender(false).Send(context.Background(), models.Outgoing{URL: p.server.URL, Body: []byte(`{}`)})
	if !errors.Is(err, models.ErrPrivateURL) {
		t.Fatalf("send to %s: %v, want ErrPrivateURL", p.server.URL, err)
	}
	if got := p.requests(); len(got) != 0 {
		t.Fatalf("the partner got %d requests, want none", len(got))
	}
	if status, err := services.NewHTTPSender(true).Send(context.Background(), models.Outgoing{URL: p.server.URL, Body: []byte(`{}`)}); err != nil || status != http.StatusOK {
		t.Fatalf("with private addresses allowed: %d %v", status, err)
	}
}

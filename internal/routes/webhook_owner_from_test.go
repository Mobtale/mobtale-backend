package routes

import (
	"context"
	"testing"
)

func TestWebhookOwnerFromNeedsAnAuthenticatedPartner(t *testing.T) {
	if _, ok := webhookOwnerFrom(context.Background()); ok {
		t.Fatal("got an owner with no partner in the context")
	}
}

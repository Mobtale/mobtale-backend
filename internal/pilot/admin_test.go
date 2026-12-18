package pilot

import (
	"context"
	"net/http"
	"testing"
)

func TestAdminSendsTheAdminToken(t *testing.T) {
	run, _ := newTestRun(t)
	var brand struct {
		BrandID string `json:"brandId"`
	}
	if err := run.admin(context.Background(), http.MethodPost, "/v1/admin/brands", map[string]any{"name": "x"}, http.StatusCreated, &brand); err != nil || brand.BrandID != "brd_1" {
		t.Fatalf("got %+v, %v", brand, err)
	}
	run.adminToken = "wrong"
	if err := run.admin(context.Background(), http.MethodPost, "/v1/admin/brands", map[string]any{"name": "x"}, http.StatusCreated, nil); err == nil {
		t.Fatal("a wrong token went through")
	}
}

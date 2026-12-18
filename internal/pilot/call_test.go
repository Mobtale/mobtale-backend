package pilot

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCallSendsAuthHeadersAndJSONAndDecodesTheAnswer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if r.Method != http.MethodPost || r.URL.Path != "/v1/thing" || r.Header.Get("Authorization") != "Bearer tok" ||
			r.Header.Get("X-Extra") != "yes" || r.Header.Get("Content-Type") != "application/json" || body["name"] != "x" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"t_1"}`))
	}))
	defer server.Close()

	var out struct {
		ID string `json:"id"`
	}
	err := NewClient(server.URL+"/", time.Second).Call(context.Background(), Request{
		Method: http.MethodPost, Path: "/v1/thing", Bearer: "tok", Headers: map[string]string{"X-Extra": "yes"},
		Body: map[string]any{"name": "x"}, WantStatus: http.StatusCreated,
	}, &out)
	if err != nil || out.ID != "t_1" {
		t.Fatalf("got %+v, %v", out, err)
	}
}

func TestCallFailsOnAnotherStatusWithAShortBody(t *testing.T) {
	long := strings.Repeat("x", maxErrorBodyBytes+100)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(long))
	}))
	defer server.Close()

	err := NewClient(server.URL, time.Second).Call(context.Background(), Request{Method: http.MethodGet, Path: "/v1/thing", WantStatus: http.StatusOK}, nil)
	var status *UnexpectedStatusError
	if !errors.As(err, &status) || status.Status != http.StatusConflict || len(status.Body) != maxErrorBodyBytes {
		t.Fatalf("err = %v, want a 409 with the body cut to %d bytes", err, maxErrorBodyBytes)
	}
}

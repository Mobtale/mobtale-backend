package pilot

import (
	"testing"
	"time"
)

func TestNewClientTrimsTheTrailingSlashAndSetsTheTimeout(t *testing.T) {
	c := NewClient("http://api.local/", 3*time.Second)
	if c.baseURL != "http://api.local" || c.http.Timeout != 3*time.Second {
		t.Fatalf("client %q with timeout %v", c.baseURL, c.http.Timeout)
	}
}

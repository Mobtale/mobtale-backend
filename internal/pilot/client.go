package pilot

import "net/http"

// Client calls the API over HTTP, the way a partner backend or the SDK would.
type Client struct {
	baseURL string
	http    *http.Client
}

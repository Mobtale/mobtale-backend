package services

import "net/http"

// HTTPSender posts webhooks over HTTP. It does not follow redirects: a
// partner that moves its endpoint sets the new URL. Each call's context
// carries its timeout.
type HTTPSender struct {
	client *http.Client
}

func NewHTTPSender() *HTTPSender {
	return &HTTPSender{client: &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

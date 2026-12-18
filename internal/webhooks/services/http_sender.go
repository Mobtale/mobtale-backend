package services

import (
	"net"
	"net/http"
	"time"
)

// HTTPSender posts webhooks over HTTP. It does not follow redirects: a
// partner that moves its endpoint sets the new URL. It connects directly,
// never through a proxy, and unless allowPrivate is set it refuses to
// connect to any address that is not public, whatever the endpoint's name
// resolves to. Each call's context carries its timeout.
type HTTPSender struct {
	client *http.Client
}

func NewHTTPSender(allowPrivate bool) *HTTPSender {
	dialer := &net.Dialer{Timeout: 30 * time.Second}
	if !allowPrivate {
		dialer.Control = refusePrivateAddress
	}
	return &HTTPSender{client: &http.Client{
		Transport: &http.Transport{
			Proxy:                 nil,
			DialContext:           dialer.DialContext,
			ForceAttemptHTTP2:     true,
			MaxIdleConns:          100,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: time.Second,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

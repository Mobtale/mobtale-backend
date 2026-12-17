package services

import (
	"bytes"
	"context"
	"io"
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/models"
)

// maxResponseBytes is how much of a partner's answer is read before closing it.
const maxResponseBytes = 64 << 10

func (s *HTTPSender) Send(ctx context.Context, o models.Outgoing) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.URL, bytes.NewReader(o.Body))
	if err != nil {
		return 0, err
	}
	for name, value := range o.Headers {
		req.Header.Set(name, value)
	}
	res, err := s.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, maxResponseBytes))
	return res.StatusCode, nil
}

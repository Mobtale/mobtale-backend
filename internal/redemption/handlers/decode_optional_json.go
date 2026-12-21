package handlers

import (
	"bytes"
	"io"
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// decodeOptionalJSON leaves dst as it is when the body is empty, so partners
// that send no body keep working; any body must be valid JSON for dst.
func decodeOptionalJSON(w http.ResponseWriter, r *http.Request, maxBytes int64, dst any) error {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBytes))
	if err != nil {
		return httpx.ErrInvalidJSON
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return nil
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	return httpx.DecodeJSON(w, r, maxBytes, dst)
}

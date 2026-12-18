package handlers

import (
	"net/http"
	"strings"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
	"github.com/Mobtale/mobtale-backend/internal/session/models"
)

// IsSessionToken says whether a request's bearer token is an SDK session
// token rather than a partner secret. It does not check the token.
func IsSessionToken(r *http.Request) bool {
	return strings.HasPrefix(httpx.BearerToken(r), models.TokenPrefix)
}

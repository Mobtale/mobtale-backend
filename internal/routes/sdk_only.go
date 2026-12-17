package routes

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/sdkclient"
	sessionhandlers "github.com/Mobtale/mobtale-backend/internal/session/handlers"
)

// sdkOnly wraps every route the SDK calls: SDK headers and minimum version
// first, then a live session token. SDK routes register through it as they
// are added.
func sdkOnly(minVersion sdkclient.Version, sessions *sessionhandlers.Sessions, h http.Handler) http.Handler {
	return sdkclient.Require(minVersion)(sessions.RequireSession(h))
}

package routes

import (
	"net/http"

	sessionhandlers "github.com/Mobtale/mobtale-backend/internal/session/handlers"
	tenancyhandlers "github.com/Mobtale/mobtale-backend/internal/tenancy/handlers"
)

// walletAuth guards the wallet routes, which two callers use: the SDK with a
// session token, and a partner backend with its API secret and the user's
// partnerUserRef. The token's prefix picks the check; either way the token is
// then checked in full. SDK headers are optional here, as the contract says.
func walletAuth(sessions *sessionhandlers.Sessions, partner *tenancyhandlers.Partner, h http.Handler) http.Handler {
	bySession := sessions.RequireSession(h)
	bySecret := partner.RequireSecret(sessions.RequirePartnerUser(h))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if sessionhandlers.IsSessionToken(r) {
			bySession.ServeHTTP(w, r)
			return
		}
		bySecret.ServeHTTP(w, r)
	})
}

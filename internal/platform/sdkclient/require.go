package sdkclient

import (
	"context"
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Require guards SDK routes. Missing or malformed SDK headers get 400; an SDK
// older than minVersion gets 426 so the host app can tell the user to update.
func Require(minVersion Version) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			version, err := ParseVersion(r.Header.Get(HeaderVersion))
			if err != nil {
				httpx.WriteError(w, r, http.StatusBadRequest, "INVALID_REQUEST", HeaderVersion+" header must be a version like 1.2.3", false)
				return
			}
			platform := r.Header.Get(HeaderPlatform)
			if !platforms[platform] {
				httpx.WriteError(w, r, http.StatusBadRequest, "INVALID_REQUEST", HeaderPlatform+" header must be android, ios or web", false)
				return
			}
			deviceID := r.Header.Get(HeaderDeviceID)
			if deviceID == "" || len(deviceID) > maxDeviceIDLength {
				httpx.WriteError(w, r, http.StatusBadRequest, "INVALID_REQUEST", HeaderDeviceID+" header must be 1 to 128 characters", false)
				return
			}
			if version.Less(minVersion) {
				httpx.WriteError(w, r, http.StatusUpgradeRequired, "SDK_VERSION_UNSUPPORTED", "this SDK version is no longer supported; update the SDK", false)
				return
			}
			client := Client{Version: version, Platform: platform, DeviceID: deviceID}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), clientContextKey{}, client)))
		})
	}
}

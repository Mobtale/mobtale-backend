package httpx

// The request headers the SDK sends, and the response headers its client reads.
// No cookies are involved: the session token travels in Authorization, so
// credentials are never allowed.
const (
	corsAllowedRequestHeaders = "Authorization, Content-Type, X-SDK-Version, X-Platform, X-Device-Id, X-Request-ID"
	corsExposedHeaders        = "Retry-After, X-Request-ID"
)

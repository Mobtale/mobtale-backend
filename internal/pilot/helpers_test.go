package pilot

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http/httptest"
)

// testSignature signs like the server does, separately from IsValidSignature.
func testSignature(secret, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "." + string(body)))
	return hex.EncodeToString(mac.Sum(nil))
}

func bytesReader(b []byte) *bytes.Reader {
	return bytes.NewReader(b)
}

func nopRecorder() *httptest.ResponseRecorder {
	return httptest.NewRecorder()
}

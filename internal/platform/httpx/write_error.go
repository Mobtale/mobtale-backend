package httpx

import "net/http"

func WriteError(w http.ResponseWriter, r *http.Request, status int, code, message string, retryable bool) {
	WriteJSON(w, status, ErrorBody{
		Code:      code,
		Message:   message,
		RequestID: RequestIDFrom(r.Context()),
		Retryable: retryable,
	})
}

package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
	"github.com/Mobtale/mobtale-backend/internal/verification/models"
)

// Complete is POST /v1/engagements/{engagementId}/complete. The SDK's
// clientCompletedAt is accepted and ignored: only the server's clock counts.
func (h *Engagements) Complete(w http.ResponseWriter, r *http.Request) {
	requester, ok := h.requesterFrom(r.Context())
	if !ok {
		httpx.WriteError(w, r, http.StatusUnauthorized, "SESSION_EXPIRED", "session token is missing, unknown or expired", true)
		return
	}
	var req struct {
		StartToken        string     `json:"startToken"`
		AnswerOptionID    string     `json:"answerOptionId"`
		IdempotencyKey    string     `json:"idempotencyKey"`
		ClientCompletedAt *time.Time `json:"clientCompletedAt"`
	}
	if err := httpx.DecodeJSON(w, r, h.maxBodyBytes, &req); err != nil {
		writeVerificationError(w, r, h.log, err)
		return
	}
	completion, err := h.verification.CompleteEngagement(r.Context(), models.CompleteRequest{
		EngagementID:   r.PathValue("engagementId"),
		StartToken:     req.StartToken,
		AnswerOptionID: req.AnswerOptionID,
		IdempotencyKey: req.IdempotencyKey,
	}, requester, time.Now())
	if err != nil {
		writeVerificationError(w, r, h.log, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusOK, newCompletionResponse(completion))
}

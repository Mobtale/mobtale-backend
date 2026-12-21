package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/payoutprofile/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// SetProfile is PUT /v1/dashboard/payout-profile. The answer is masked, so
// the numbers sent never come back.
func (d *Dashboard) SetProfile(w http.ResponseWriter, r *http.Request) {
	editor, ok := d.editorFrom(r.Context())
	if !ok {
		writeNotPublisher(w, r)
		return
	}
	var req struct {
		AccountHolderName string `json:"accountHolderName"`
		RegisteredAddress string `json:"registeredAddress"`
		AccountNumber     string `json:"accountNumber"`
		IFSC              string `json:"ifsc"`
		PAN               string `json:"pan"`
		GSTIN             string `json:"gstin"`
	}
	if err := httpx.DecodeJSON(w, r, d.maxBodyBytes, &req); err != nil {
		writeProfileError(w, r, d.log, err)
		return
	}
	masked, err := d.profiles.Set(r.Context(), editor, models.ProfileChange{
		AccountHolderName: req.AccountHolderName, RegisteredAddress: req.RegisteredAddress, AccountNumber: req.AccountNumber, IFSC: req.IFSC, PAN: req.PAN, GSTIN: req.GSTIN,
	}, time.Now())
	if err != nil {
		writeProfileError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newMaskedResponse(masked))
}

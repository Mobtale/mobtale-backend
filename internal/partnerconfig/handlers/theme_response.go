package handlers

import "github.com/Mobtale/mobtale-backend/internal/partnerconfig/models"

type themeResponse struct {
	Mode            string `json:"mode"`
	PrimaryColor    string `json:"primaryColor,omitempty"`
	BackgroundColor string `json:"backgroundColor,omitempty"`
	TextColor       string `json:"textColor,omitempty"`
	FontFamily      string `json:"fontFamily,omitempty"`
	CornerRadiusPx  *int   `json:"cornerRadiusPx,omitempty"`
}

func newThemeResponse(t models.Theme) themeResponse {
	return themeResponse{
		Mode:            t.Mode,
		PrimaryColor:    t.PrimaryColor,
		BackgroundColor: t.BackgroundColor,
		TextColor:       t.TextColor,
		FontFamily:      t.FontFamily,
		CornerRadiusPx:  t.CornerRadiusPx,
	}
}

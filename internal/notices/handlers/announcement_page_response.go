package handlers

import "github.com/Mobtale/mobtale-backend/internal/notices/models"

type announcementPageResponse struct {
	Items      []announcementResponse `json:"items"`
	NextCursor string                 `json:"nextCursor,omitempty"`
}

func newAnnouncementPageResponse(p models.AnnouncementPage) announcementPageResponse {
	items := make([]announcementResponse, 0, len(p.Items))
	for _, a := range p.Items {
		items = append(items, newAnnouncementResponse(a))
	}
	return announcementPageResponse{Items: items, NextCursor: p.NextCursor}
}

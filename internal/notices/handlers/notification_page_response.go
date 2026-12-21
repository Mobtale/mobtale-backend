package handlers

import "github.com/Mobtale/mobtale-backend/internal/notices/models"

type notificationPageResponse struct {
	Items       []notificationResponse `json:"items"`
	UnreadCount int                    `json:"unreadCount"`
	NextCursor  string                 `json:"nextCursor,omitempty"`
}

func newNotificationPageResponse(p models.NotificationPage) notificationPageResponse {
	items := make([]notificationResponse, 0, len(p.Items))
	for _, n := range p.Items {
		items = append(items, newNotificationResponse(n))
	}
	return notificationPageResponse{Items: items, UnreadCount: p.UnreadCount, NextCursor: p.NextCursor}
}

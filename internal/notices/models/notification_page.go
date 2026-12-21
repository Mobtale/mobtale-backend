package models

type NotificationPage struct {
	Items       []Notification
	UnreadCount int
	NextCursor  string
}

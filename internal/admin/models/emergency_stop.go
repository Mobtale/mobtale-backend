package models

import "time"

type EmergencyStop struct {
	ID        string
	Reason    string
	StartedBy string
	StartedAt time.Time
	ClearedBy string
	ClearedAt *time.Time
}

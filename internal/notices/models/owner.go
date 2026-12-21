package models

// Owner is whose dashboard users see a notification. A Mobtale owner has no ID.
type Owner struct {
	Kind string
	ID   string
}

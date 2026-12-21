package models

// Caller is the dashboard user working with tickets. Mobtale callers (super
// admins) see and answer every ticket and own none.
type Caller struct {
	UserID  string
	Name    string
	Owner   Owner
	Mobtale bool
}

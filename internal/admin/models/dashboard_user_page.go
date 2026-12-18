package models

type DashboardUserPage struct {
	Users []DashboardUser
	// NextAfter is the id to list after for the next page; empty on the last.
	NextAfter string
}

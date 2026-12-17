package config

// An empty Token keeps the admin routes off.
type Admin struct {
	Token string
	// Page sizes for admin lists: used when none is asked for, and the most
	// one page may hold.
	PageSizeDefault int
	PageSizeMax     int
}

package models

type Settings struct {
	// BootstrapToken is MOBTALE_ADMIN_TOKEN; it acts as a super admin.
	BootstrapToken  string
	PageSizeDefault int
	PageSizeMax     int
}

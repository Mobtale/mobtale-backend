package models

const (
	// TeamOwner may do everything its role allows and manage the team.
	TeamOwner = "owner"
	// TeamEditor may do everything its role allows except manage the team.
	TeamEditor = "editor"
	// TeamViewer may only look.
	TeamViewer = "viewer"
)

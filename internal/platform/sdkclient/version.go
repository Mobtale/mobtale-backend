package sdkclient

// Version is a semantic version: MAJOR.MINOR.PATCH with an optional
// pre-release tag, such as 1.4.0 or 1.4.0-beta.2.
type Version struct {
	Major      int
	Minor      int
	Patch      int
	PreRelease string
}

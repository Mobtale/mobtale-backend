package sdkclient

// Less reports whether v is older than other. A pre-release is older than
// the release it leads to; two pre-releases of one version compare as text.
func (v Version) Less(other Version) bool {
	if v.Major != other.Major {
		return v.Major < other.Major
	}
	if v.Minor != other.Minor {
		return v.Minor < other.Minor
	}
	if v.Patch != other.Patch {
		return v.Patch < other.Patch
	}
	switch {
	case v.PreRelease == other.PreRelease:
		return false
	case v.PreRelease == "":
		return false
	case other.PreRelease == "":
		return true
	default:
		return v.PreRelease < other.PreRelease
	}
}

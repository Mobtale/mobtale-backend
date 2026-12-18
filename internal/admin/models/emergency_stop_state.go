package models

type EmergencyStopState struct {
	Active bool
	// Latest is the active stop, or the last one cleared; nil if there was none.
	Latest *EmergencyStop
}

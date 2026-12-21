package models

// Where a campaign stands for a publisher: not started yet, serving, paused
// by Mobtale, or over (ended, or past its end time).
const (
	PhaseUpcoming = "upcoming"
	PhaseRunning  = "running"
	PhasePaused   = "paused"
	PhaseEnded    = "ended"
)

package domain

const (
	StateQueued     = "queued"
	StateRunning    = "running"
	StateReview     = "review"
	StateBlocked    = "blocked"
	StateDone       = "done"
	StateFailed     = "failed"
	StateCanceled   = "canceled"
	StateContinued  = "continued"
	HandoffLead     = "lead"
	HandoffRelaying = "relaying"
	HandoffPlanning = "planning"
	HandoffSent     = "sent"
	HandoffAnswered = "answered"
	HandoffProposed = "proposed"
	HandoffError    = "error"
	OfficeCTOID     = -1
)

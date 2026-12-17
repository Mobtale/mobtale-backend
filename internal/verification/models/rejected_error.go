package models

// RejectedError is a rejected completion. It is ErrFraudDetected to callers;
// Reason is for the server's log only.
type RejectedError struct {
	EngagementID string
	Reason       string
}

func (e RejectedError) Error() string {
	return ErrFraudDetected.Error()
}

func (e RejectedError) Is(target error) bool {
	return target == ErrFraudDetected
}

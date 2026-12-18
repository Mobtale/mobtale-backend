package models

// Why a completion was rejected. Stored and logged, never sent to the SDK.
const (
	RejectionDeviceMismatch = "device_mismatch"
	RejectionTooFast        = "too_fast"
)

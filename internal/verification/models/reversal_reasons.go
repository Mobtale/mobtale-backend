package models

// Why an admin reverses an engagement's payment. Migration 0012 allows the
// same three.
const (
	ReversalFraud       = "fraud"
	ReversalBrandRefund = "brand_refund"
	ReversalMistake     = "mistake"
)

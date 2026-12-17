package models

const (
	IssueUnbalancedTransaction = "unbalanced_transaction"
	IssueBalanceMismatch       = "balance_mismatch"
)

type IntegrityIssue struct {
	Kind   string
	ID     int64
	Detail string
}

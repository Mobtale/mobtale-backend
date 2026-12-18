package models

// Issue is one place where two records that must agree do not. Ref names the
// record to look at (an engagement, redemption or ledger transaction id),
// never a user.
type Issue struct {
	Check  string
	Ref    string
	Detail string
}

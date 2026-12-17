package models

// Credit is how the SDK names and values the partner's credit.
type Credit struct {
	Name string
	// IconURL may be empty.
	IconURL    string
	ValuePaise int64
}

package models

// Started is a started engagement and its start token. Created is false when
// the delivery was started before and the original engagement came back.
type Started struct {
	Engagement Engagement
	StartToken string
	Created    bool
}

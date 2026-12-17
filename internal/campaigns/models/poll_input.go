package models

type PollInput struct {
	Question         string
	OptionLabels     []string
	TimeLimitSeconds *int
}

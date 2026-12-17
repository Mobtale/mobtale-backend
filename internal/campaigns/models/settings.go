package models

import "time"

type Settings struct {
	CreditValuePaise int64
	// DayLocation decides where a day starts for daily budgets.
	DayLocation     *time.Location
	PageSizeDefault int
	PageSizeMax     int
}

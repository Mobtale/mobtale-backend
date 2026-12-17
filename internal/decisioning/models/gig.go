package models

import "time"

type Gig struct {
	DeliveryToken            string
	DeliveryExpiresAt        time.Time
	BrandName                string
	EstimatedDurationSeconds int
	Candidate                Candidate
}

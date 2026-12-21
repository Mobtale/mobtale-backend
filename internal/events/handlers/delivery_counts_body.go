package handlers

import "github.com/Mobtale/mobtale-backend/internal/events/models"

type deliveryCountsBody struct {
	Requests        int64 `json:"requests"`
	Filled          int64 `json:"filled"`
	NoGigs          int64 `json:"noGigs"`
	DailyCapReached int64 `json:"dailyCapReached"`
	Paused          int64 `json:"paused"`
	Served          int64 `json:"served"`
}

func newDeliveryCountsBody(c models.DeliveryCounts) deliveryCountsBody {
	return deliveryCountsBody{Requests: c.Requests, Filled: c.Filled, NoGigs: c.NoGigs, DailyCapReached: c.DailyCapReached, Paused: c.Paused, Served: c.Served}
}

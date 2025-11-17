package events

type BookingCreatedPayload struct {
	BookingID uint `json:"booking_id"`
	TripID    uint `json:"trip_id"`
}

type BookingFinalizedPayload struct {
	BookingID uint `json:"booking_id"`
	TripID    uint `json:"trip_id"`
}

type BookingConfirmedPayload struct {
	BookingID uint `json:"booking_id"`
	TripID    uint `json:"trip_id"`
}

type BookingFailedPayload struct {
	BookingID uint   `json:"booking_id"`
	TripID    uint   `json:"trip_id"`
	Reason    string `json:"reason"`
}

type BookingProgressPayload struct {
	BookingID uint   `json:"booking_id"`
	Step      string `json:"step"`
	Message   string `json:"message"`
	Completed bool   `json:"completed"`
}

// Payment event payloads
type PaymentCreatedPayload struct {
	PaymentID uint    `json:"payment_id"`
	BookingID uint    `json:"booking_id"`
	Amount    float64 `json:"amount"`
	Status    string  `json:"status"`
}

type PaymentCompletedPayload struct {
	PaymentID uint    `json:"payment_id"`
	BookingID uint    `json:"booking_id"`
	Amount    float64 `json:"amount"`
}

type PaymentFailedPayload struct {
	PaymentID uint    `json:"payment_id"`
	BookingID uint    `json:"booking_id"`
	Amount    float64 `json:"amount"`
	Reason    string  `json:"reason"`
}

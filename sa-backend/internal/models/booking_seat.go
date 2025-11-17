package models

type BookingSeat struct {
	Base

	BookingID uint     `json:"booking_id"`
	Booking   *Booking `json:"booking"`

	PassengerID uint       `json:"passenger_id"`
	Passenger   *Passenger `json:"passenger"`

	SeatID uint  `json:"seat_id"`
	Seat   *Seat `json:"seat"`
}

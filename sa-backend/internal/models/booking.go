package models

const (
	BookingDrafting  = "DRAFTING"
	BookingPending   = "PENDING"
	BookingCanceled  = "CANCELED"
	BookingConfirmed = "CONFIRMED"
)

type Booking struct {
	Base

	UserID *uint `json:"user_id"`
	User   *User `json:"user"`

	TripID uint  `json:"trip_id"`
	Trip   *Trip `json:"trip"`

	Payment *Payment `json:"payment"`

	Status        string  `json:"status"       gorm:"size:30"`
	Subtotal      float64 `json:"subtotal"     gorm:"type:decimal(10,2)"`
	DiscountTotal float64 `json:"discount_total" gorm:"type:decimal(10,2)"`
	FinalTotal    float64 `json:"final_total"  gorm:"type:decimal(10,2)"`
}

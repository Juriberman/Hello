package models

type Payment struct {
	Base
	BookingID uint     `json:"booking_id" gorm:"not null;unique;index"`
	Booking   *Booking `json:"booking" gorm:"foreignKey:BookingID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`

	Amount        float64 `json:"amount"          gorm:"not null;check:amount > 0"`
	PaymentStatus string  `json:"payment_status"  gorm:"type:text;not null;default:'PENDING'"`
}

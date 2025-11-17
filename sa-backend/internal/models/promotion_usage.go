package models

import "time"

type PromotionUsage struct {
	Base

	BookingID uint     `json:"booking_id" gorm:"not null;index;uniqueIndex:uniq_booking_promotion"`
	Booking   *Booking `json:"booking" gorm:"foreignKey:BookingID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`

	PromotionCode string     `json:"promotion_code" gorm:"size:64;not null;index;uniqueIndex:uniq_booking_promotion"`
	Promotion     *Promotion `json:"promotion" gorm:"foreignKey:PromotionCode;references:PromotionCode;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`

	UsedAt time.Time `json:"used_at" gorm:"type:datetime;not null;autoCreateTime"`
}

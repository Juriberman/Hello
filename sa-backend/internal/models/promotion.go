package models

import "time"

type DiscountType string

const (
	DiscountFixed   DiscountType = "fixed"
	DiscountPercent DiscountType = "percent"
)

type Promotion struct {
	Base

	Name          string       `json:"name"`
	PromotionCode string       `json:"promotion_code" gorm:"uniqueIndex;not null"`
	Description   string       `json:"description"`
	DiscountType  DiscountType `json:"discount_type" gorm:"type:text;not null"`
	DiscountValue float64      `json:"discount_value" gorm:"not null"`
	UsageLimit    *int         `json:"usage_limit"`
	UseCount      int          `json:"use_count" gorm:"default:0;not null"`
	StartsAt      *time.Time   `json:"starts_at"`
	EndsAt        *time.Time   `json:"ends_at"`
	IsActive      bool         `json:"is_active" gorm:"default:true;not null"`
}

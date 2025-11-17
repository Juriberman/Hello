package models

type Baggage struct {
	Base

	BaggageId string  `json:"baggage_id" gorm:"not null;uniqueIndex;size:50"`
	Weight    float64 `json:"weight"     gorm:"type:decimal(10,2);not null"`

	// FK: ผู้โดยสาร (1 ── 0..*)
	PassengerID uint      `json:"passenger_id" gorm:"not null;index"`
	Passenger   Passenger `json:"-" gorm:"foreignKey:PassengerID;references:ID"`

	// FK: Trip (0..* ── 1) → null ได้
	TripID *uint `json:"trip_id,omitempty" gorm:"index"`
	Trip   *Trip `json:"-" gorm:"foreignKey:TripID;references:ID"`

	// FK: ประเภทกระเป๋า (1 ── 0..*)
	BaggageTypeID uint        `json:"baggage_type_id" gorm:"not null;index"`
	BaggageType   BaggageType `json:"-" gorm:"foreignKey:BaggageTypeID;references:ID"`

	// FK: สถานะกระเป๋า (1 ── 0..*)
	BaggageStatusID uint          `json:"baggage_status_id" gorm:"not null;index"`
	BaggageStatus   BaggageStatus `json:"-" gorm:"foreignKey:BaggageStatusID;references:ID"`
}

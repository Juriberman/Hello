package models

type BaggageType struct {
	Base

	BaggageTypeId string `json:"baggage_type_id" gorm:"not null;uniqueIndex;size:50"`
	Type          string `json:"type"            gorm:"size:50;not null"`

	Baggages []Baggage `json:"-" gorm:"foreignKey:BaggageTypeID;references:ID"`
}

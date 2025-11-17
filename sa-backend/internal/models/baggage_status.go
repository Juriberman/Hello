package models

type BaggageStatus struct {
	Base

	BaggageStatusId string `json:"baggage_status_id" gorm:"not null;uniqueIndex;size:50"`
	Status          string `json:"status"            gorm:"size:50;not null"`

	Baggages []Baggage `json:"-" gorm:"foreignKey:BaggageStatusID;references:ID"`
}

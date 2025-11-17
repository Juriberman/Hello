package models

type PassengerStatus struct {
	Base
	Name string `json:"name" gorm:"not null"`
}

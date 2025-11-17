package models

type StaffStatus struct {
	Base

	Status string `json:"status" gorm:"size:50;not null"`
}

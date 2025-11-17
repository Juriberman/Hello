package models

type FeedbackStatus struct {
	Base

	Name string `json:"name" gorm:"type:varchar(255);unique;not null"`
}

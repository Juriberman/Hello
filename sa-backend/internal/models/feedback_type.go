package models

type FeedbackType struct {
	Base
	Name string `json:"name" gorm:"size:100;unique;not null"`
}

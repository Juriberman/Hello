package models

type Passenger struct {
	Base

	Name      string `json:"name" gorm:"not null"`
	Phone     string `json:"phone" gorm:"not null"`
	CitizenID string `json:"citizen_id" gorm:"not null;unique"`

	UserID *uint `json:"user_id"`
	User   *User `json:"user" gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`

	StatusID uint            `json:"status_id"`
	Status   PassengerStatus `json:"status"`
}

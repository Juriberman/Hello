package models

type FeedBack struct {
	Base

	Name            string `json:"name" gorm:"size:100"`
	Email           string `json:"email" gorm:"size:100"`
	Phonenumber     string `json:"phonenumber" gorm:"size:15"`
	FeedbackDetails string `json:"feedback_details" gorm:"size:500"`

	BookingID *uint    `json:"booking_id"`
	Booking   *Booking `json:"booking"`

	LicensePlate string  `json:"license_plate"`
	Vehicle      Vehicle `json:"vehicle" gorm:"foreignKey:LicensePlate;references:LicensePlate"`

	FeedbackTypeName string       `json:"feedback_typename"`
	FeedbackType     FeedbackType `json:"feedback_type" gorm:"foreignKey:FeedbackTypeName;references:Name"`

	FeedbackStatusID uint           `json:"feedback_status_id"`
	FeedbackStatus   FeedbackStatus `json:"feedback_status" gorm:"foreignKey:FeedbackStatusID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
}

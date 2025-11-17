package models

type VehicleStatus struct {
	Base

	Name     string    `json:"type_name" gorm:"type:varchar(255);unique;not null"`
	Vehicles []Vehicle `json:"vehicles,omitempty" gorm:"foreignKey:StatusID"`
}

package models

type Seat struct {
	Base

	Name string `json:"name" gorm:"type:varchar(50);not null;uniqueIndex:uidx_vehicle_seat"`

	VehicleID uint     `json:"vehicle_id" gorm:"not null;index;uniqueIndex:uidx_vehicle_seat"`
	Vehicle   *Vehicle `json:"vehicle" gorm:"foreignKey:VehicleID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

package models

type Vehicle struct {
	Base

	LicensePlate string `json:"license_plate" gorm:"type:varchar(50);unique;not null"`
	Model        string `json:"model"         gorm:"type:varchar(100);not null"`

	TypeID      uint        `json:"type_id"   gorm:"index;not null"`
	VehicleType VehicleType `json:"vehicle_type" gorm:"foreignKey:TypeID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`

	StatusID      uint          `json:"status_id" gorm:"index;not null"`
	VehicleStatus VehicleStatus `json:"vehicle_status" gorm:"foreignKey:StatusID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`

	Trips []Trip `json:"trips,omitempty" gorm:"foreignKey:VehicleID"`

	Seats []Seat `json:"seats,omitempty" gorm:"foreignKey:VehicleID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`

	CurrentStationID *uint   `json:"current_station_id" gorm:"index"`
	CurrentStation   Station `json:"current_station" gorm:"foreignKey:CurrentStationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`
}

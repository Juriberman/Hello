package models

import "time"

type Trip struct {
	Base

	RouteID uint  `json:"route_id" gorm:"index;not null"`
	Route   Route `json:"route" gorm:"foreignKey:RouteID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`

	VehicleID uint    `json:"vehicle_id" gorm:"index:idx_vehicle_departure,priority:1;not null"`
	Vehicle   Vehicle `json:"vehicle" gorm:"foreignKey:VehicleID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`

	DepartureTimestamp time.Time `json:"departure_timestamp" gorm:"index:idx_vehicle_departure,priority:2;not null"`
	BasePrice          float64   `json:"base_price"`
	SeatCount          int       `json:"seat_count"`

	Status string `json:"status" gorm:"type:varchar(20);not null;default:scheduled"`

	StaffAssignments []TripStaff `json:"staff_assignments,omitempty"`
}

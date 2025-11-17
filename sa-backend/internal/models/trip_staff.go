package models

import "time"

const (
	StaffRoleDriver    = "driver"
	StaffRoleAttendant = "attendant"
)

type TripStaff struct {
	TripID  uint `json:"trip_id"  gorm:"primaryKey;index;not null;uniqueIndex:uniq_trip_staff;uniqueIndex:uniq_trip_role_order"`
	StaffID uint `json:"staff_id" gorm:"primaryKey;index;not null;uniqueIndex:uniq_trip_staff"`

	Trip  Trip  `json:"-"     gorm:"foreignKey:TripID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Staff Staff `json:"staff" gorm:"foreignKey:StaffID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`

	Role string `json:"role"  gorm:"type:varchar(20);not null;uniqueIndex:uniq_trip_role_order"`

	Order int `json:"order" gorm:"not null;default:1;uniqueIndex:uniq_trip_role_order"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (TripStaff) TableName() string { return "trip_staffs" }

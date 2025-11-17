package models

type Route struct {
	Base

	OriginID uint     `json:"origin_id"      gorm:"index;not null"`
	Origin   *Station `json:"origin"      gorm:"foreignKey:OriginID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`

	DestinationID uint     `json:"destination_id" gorm:"index;not null"`
	Destination   *Station `json:"destination" gorm:"foreignKey:DestinationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`

	DistanceKM    float64 `json:"distance_km"`
	DurationHours float64 `json:"duration_hours"`

	Trips []Trip `json:"trips,omitempty" gorm:"foreignKey:RouteID"`
}

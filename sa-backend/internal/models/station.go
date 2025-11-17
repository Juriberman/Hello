package models

type Station struct {
	Base

	Name     string `json:"name" gorm:"type:varchar(255);not null;uniqueIndex:uidx_station_province"`
	Province string `json:"province" gorm:"type:varchar(100);not null;index;uniqueIndex:uidx_station_province"`
}

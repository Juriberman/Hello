package models

type Staff struct {
	Base

	Code     string  `json:"code"     gorm:"not null;uniqueIndex;size:50"`
	Name     string  `json:"name"     gorm:"not null;size:100"`
	Phone    string  `json:"phone"    gorm:"size:30"`
	Email    string  `json:"email"    gorm:"size:120;uniqueIndex"`
	Position string  `json:"position" gorm:"size:50"`
	Salary   float64 `json:"salary"  gorm:"type:decimal(12,2);not null;default:0"`

	StatusID uint         `json:"status_id"`
	Status   *StaffStatus `gorm:"foreignKey:StatusID;references:ID" json:"status"`
}

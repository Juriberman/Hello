package models

type Permission struct {
	Base

	Name        string `json:"name" gorm:"unique;not null"`
	Resource    string `json:"resource" gorm:"not null"`
	Action      string `json:"action" gorm:"not null"`
	Description string `json:"description"`
	Roles       []Role `json:"roles,omitempty" gorm:"many2many:role_permissions;"`
}

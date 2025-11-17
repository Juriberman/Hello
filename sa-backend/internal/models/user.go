package models

type User struct {
	Base

	Email        string `json:"email" gorm:"unique;not null"`
	PasswordHash string `json:"-" gorm:"not null"`
	Roles        []Role `json:"roles" gorm:"many2many:user_roles;"`

	Passenger *Passenger `json:"passenger" gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}

// GetPermissions returns all permissions for the user through their roles
func (u *User) GetPermissions() []Permission {
	var permissions []Permission
	permissionMap := make(map[uint]Permission)

	for _, role := range u.Roles {
		for _, permission := range role.Permissions {
			if _, exists := permissionMap[permission.ID]; !exists {
				permissionMap[permission.ID] = permission
				permissions = append(permissions, permission)
			}
		}
	}

	return permissions
}

// HasPermission checks if user has a specific permission
func (u *User) HasPermission(resource, action string) bool {
	for _, role := range u.Roles {
		for _, permission := range role.Permissions {
			if permission.Resource == resource && permission.Action == action {
				return true
			}
		}
	}
	return false
}

// HasRole checks if user has a specific role
func (u *User) HasRole(roleName string) bool {
	for _, role := range u.Roles {
		if role.Name == roleName {
			return true
		}
	}
	return false
}

package dynamicquery

import (
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name   string
	Email  string
	Age    int
	Status string

	CompanyRefer string        // belongs-to
	Company      Company       `gorm:"foreignKey:CompanyRefer;references:Code"`
	Address      Address       // has-one
	CreditCards  []*CreditCard // has-many
	Roles        []*Role       `gorm:"many2many:user_roles;"` // many-to-many
}

type Company struct {
	gorm.Model
	Code   string
	Name   string
	Users  []*User `gorm:"foreignKey:CompanyRefer"`
	TypeID uint
	Type   CompanyType
}

type CompanyType struct {
	gorm.Model
	Name string
}

type Address struct {
	gorm.Model
	Line     string
	PostCode string
	UserID   uint
	User     *User
}

type CreditCard struct {
	gorm.Model
	Number string
	UserID uint
	User   User
}

type Role struct {
	gorm.Model
	Name  string
	Users []*User `gorm:"many2many:user_roles;"`
}

type UserRole struct {
	UserID uint `json:"user_id" gorm:"primaryKey"`
	RoleID uint `json:"role_id" gorm:"primaryKey"`
	User   User `json:"user"`
	Role   Role `json:"role"`
}

func setupTestDB(t *testing.T) (*gorm.DB, *Registry) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to open test database: %v", err)
	}

	models := []any{&User{}, &Company{}, &Address{}, &CreditCard{}, &Role{}, &UserRole{}}

	err = db.AutoMigrate(models...)
	if err != nil {
		t.Fatalf("Failed to migrate test database: %v", err)
	}

	reg, err := NewRegistry(db, models)
	if err != nil {
		t.Fatalf("Failed to create a registry: %v", err)
	}

	return db, reg
}

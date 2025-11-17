package dynamicquery

import (
	"reflect"
	"testing"
)

func TestRegistry(t *testing.T) {
	_, reg := setupTestDB(t)

	t.Run("GetModelType", func(t *testing.T) {
		// test with struct instance
		userType := reg.GetModelType(User{})
		if userType.Name() != "User" {
			t.Errorf("Expected 'User', got '%s'", userType.Name())
		}

		// test with pointer
		userPtrType := reg.GetModelType(&User{})
		if userPtrType.Name() != "User" {
			t.Errorf("Expected 'User', got '%s'", userPtrType.Name())
		}

		// test with slice
		userSliceType := reg.GetModelType([]User{})
		if userSliceType.Name() != "User" {
			t.Errorf("Expected 'User', got '%s'", userSliceType.Name())
		}

		// test with slice pointer
		userSlicePointerType := reg.GetModelType([]*User{})
		if userSliceType.Name() != "User" {
			t.Errorf("Expected 'User', got '%s'", userSlicePointerType.Name())
		}

		// test with reflect.Type
		reflectType := reg.GetModelType(reflect.TypeOf(User{}))
		if reflectType.Name() != "User" {
			t.Errorf("Expected 'User', got '%s'", reflectType.Name())
		}
	})

	t.Run("GetTableName", func(t *testing.T) {
		userType := reg.GetModelType(User{})
		tableName := reg.GetTableName(userType)
		if tableName != "users" { // gORM default pluralization
			t.Errorf("Expected 'users', got '%s'", tableName)
		}
	})

	t.Run("GetColumnName", func(t *testing.T) {
		columnName := reg.GetColumnName("CompanyID")
		if columnName != "company_id" { // gORM snake_case convention
			t.Errorf("Expected 'company_id', got '%s'", columnName)
		}
	})
}

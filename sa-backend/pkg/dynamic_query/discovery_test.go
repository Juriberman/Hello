package dynamicquery

import (
	"reflect"
	"testing"
)

func TestColumnDiscovery(t *testing.T) {
	_, reg := setupTestDB(t)

	t.Run("GetAvailableColumns", func(t *testing.T) {
		columns, exists := reg.GetAvailableColumns(User{})
		if !exists {
			t.Fatal("Expected columns to exist for User model")
		}

		expectedColumns := []string{"id", "created_at", "updated_at", "deleted_at", "name", "email", "age", "status", "company_refer"}
		for _, expectedCol := range expectedColumns {
			if _, found := columns[expectedCol]; !found {
				t.Errorf("Expected column '%s' not found", expectedCol)
			}
		}
	})

	t.Run("GetColumnInfo", func(t *testing.T) {
		// test string column
		nameCol, exists := reg.GetColumnInfo(User{}, "name")
		if !exists {
			t.Fatal("Expected 'name' column to exist")
		}
		if nameCol.Name != "name" {
			t.Errorf("Expected column name 'name', got '%s'", nameCol.Name)
		}
		if nameCol.GoType.Kind() != reflect.String {
			t.Errorf("Expected string type, got %v", nameCol.GoType.Kind())
		}

		// test integer column
		idCol, exists := reg.GetColumnInfo(User{}, "id")
		if !exists {
			t.Fatal("Expected 'id' column to exist")
		}
		if idCol.GoType.Kind() != reflect.Uint {
			t.Errorf("Expected int type, got %v", idCol.GoType.Kind())
		}

		// test foreign key column
		companyIdCol, exists := reg.GetColumnInfo(User{}, "company_refer")
		if !exists {
			t.Fatal("Expected 'company_refer' column to exist")
		}
		if companyIdCol.GoType.Kind() != reflect.String {
			t.Errorf("Expected int type for foreign key, got %v", companyIdCol.GoType.Kind())
		}

		// test non-existent column
		_, exists = reg.GetColumnInfo(User{}, "nonexistent")
		if exists {
			t.Error("Expected 'nonexistent' column to not exist")
		}
	})
}

func TestRelationshipDiscovery(t *testing.T) {
	_, reg := setupTestDB(t)

	t.Run("GetRelationships", func(t *testing.T) {
		relationships, exists := reg.GetRelationships(User{})
		if !exists {
			t.Fatal("Expected relationships to exist for User model")
		}

		expectedRelationships := []string{"company", "address", "credit_cards", "roles"}
		for _, expectedRel := range expectedRelationships {
			if _, found := relationships[expectedRel]; !found {
				t.Errorf("Expected relationship '%s' not found in User model", expectedRel)
			}
		}
	})

	t.Run("BelongsTo relationship", func(t *testing.T) {
		companyRel, exists := reg.GetRelationship(User{}, "company")
		if !exists {
			t.Fatal("Expected 'company' relationship to exist")
		}

		if companyRel.Type != BelongsTo {
			t.Errorf("Expected BelongsTo relationship, got %s", companyRel.Type)
		}
		if companyRel.TargetModel.Name() != "Company" {
			t.Errorf("Expected target model 'Company', got '%s'", companyRel.TargetModel.Name())
		}
		if companyRel.ForeignKey != "company_refer" {
			t.Errorf("Expected foreign key 'company_refer', got '%s'", companyRel.ForeignKey)
		}
	})

	t.Run("HasOne relationship", func(t *testing.T) {
		addressRel, exists := reg.GetRelationship(User{}, "address")
		if !exists {
			t.Fatal("Expected 'address' relationship to exist")
		}

		if addressRel.Type != HasOne {
			t.Errorf("Expected HasOne relationship, got %s", addressRel.Type)
		}
		if addressRel.TargetModel.Name() != "Address" {
			t.Errorf("Expected target model 'Address', got '%s'", addressRel.TargetModel.Name())
		}
	})

	t.Run("HasMany relationship", func(t *testing.T) {
		creditCardsRel, exists := reg.GetRelationship(User{}, "credit_cards")
		if !exists {
			t.Fatal("Expected 'credit_cards' relationship to exist")
		}

		if creditCardsRel.Type != HasMany {
			t.Errorf("Expected HasMany relationship, got %s", creditCardsRel.Type)
		}
		if creditCardsRel.TargetModel.Name() != "CreditCard" {
			t.Errorf("Expected target model 'CreditCard', got '%s'", creditCardsRel.TargetModel.Name())
		}
	})

	t.Run("ManyToMany relationship", func(t *testing.T) {
		rolesRel, exists := reg.GetRelationship(User{}, "roles")
		if !exists {
			t.Fatal("Expected 'roles' relationship to exist")
		}

		if rolesRel.Type != Many2Many {
			t.Errorf("Expected Many2Many relationship, got %s", rolesRel.Type)
		}
		if rolesRel.TargetModel.Name() != "Role" {
			t.Errorf("Expected target model 'Role', got '%s'", rolesRel.TargetModel.Name())
		}
		if rolesRel.JoinTable != "user_roles" {
			t.Errorf("Expected join table 'user_roles', got '%s'", rolesRel.JoinTable)
		}
		if rolesRel.JoinForeignKey != "user_id" {
			t.Errorf("Expected join foreign key 'user_id', got '%s'", rolesRel.JoinForeignKey)
		}
		if rolesRel.JoinReferences != "role_id" {
			t.Errorf("Expected join reference 'role_id', got '%s'", rolesRel.JoinReferences)
		}
	})

	t.Run("Non-existent relationship", func(t *testing.T) {
		_, exists := reg.GetRelationship(User{}, "nonexistent")
		if exists {
			t.Error("Expected 'nonexistent' relationship to not exist")
		}
	})
}

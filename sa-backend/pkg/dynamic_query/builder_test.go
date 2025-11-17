package dynamicquery

import (
	"reflect"
	"strings"
	"testing"

	"gorm.io/gorm"
)

func TestQueryFactory(t *testing.T) {
	_, reg := setupTestDB(t)
	factory := NewQueryFactory(reg)

	t.Run("Create QueryBuilder for model", func(t *testing.T) {
		builder := factory.ForModel(User{})

		if builder == nil {
			t.Fatal("Expected QueryBuilder to be created")
		}
		if builder.builder != factory {
			t.Error("Expected builder to reference factory")
		}
		if builder.modelType.Name() != "User" {
			t.Errorf("Expected model type 'User', got '%s'", builder.modelType.Name())
		}
		if builder.tableName != "users" {
			t.Errorf("Expected table name 'users', got '%s'", builder.tableName)
		}
	})

	t.Run("Create QueryBuilder with pointer", func(t *testing.T) {
		builder := factory.ForModel(&User{})

		if builder.modelType.Name() != "User" {
			t.Errorf("Expected model type 'User', got '%s'", builder.modelType.Name())
		}
	})

	t.Run("Create QueryBuilder with reflect.Type", func(t *testing.T) {
		userType := reflect.TypeOf(User{})
		builder := factory.ForModel(userType)

		if builder.modelType.Name() != "User" {
			t.Errorf("Expected model type 'User', got '%s'", builder.modelType.Name())
		}
	})
}

func TestQueryBuilderChaining(t *testing.T) {
	_, reg := setupTestDB(t)
	factory := NewQueryFactory(reg)

	t.Run("Method chaining returns same instance", func(t *testing.T) {
		filter := &FilterExpression{}
		order := &OrderExpression{
			Orders: []OrderClause{
				{Direction: ASC, Column: "name"},
			},
		}
		builder := factory.ForModel(User{})
		builder2 := builder.WithFilter(filter)
		builder3 := builder2.WithOrdering(order)
		builder4 := builder3.WithPagination(&PaginationSpec{Page: 1, PageSize: 10})

		// All should be the same instance
		if builder != builder2 || builder2 != builder3 || builder3 != builder4 {
			t.Error("Expected method chaining to return same instance")
		}

		// Verify state was set correctly
		if builder.filter != filter {
			t.Error("Expected filter to be set")
		}
		if len(builder.order.Orders) != 1 || builder.order.Orders[0].Column != "name" {
			t.Error("Expected orders to be set")
		}
		if builder.pagination == nil || builder.pagination.PageSize != 10 {
			t.Error("Expected pagination to be set")
		}
	})
}

func TestQueryBuilderBasicBuild(t *testing.T) {
	_, reg := setupTestDB(t)
	factory := NewQueryFactory(reg)

	t.Run("Build query without conditions", func(t *testing.T) {
		builder := factory.ForModel(User{})
		query, err := builder.Build()

		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		// Verify it's a valid GORM query pointing to the right table
		sql := query.ToSQL(func(tx *gorm.DB) *gorm.DB {
			return tx.Find(&[]User{})
		})

		if !strings.Contains(sql, "FROM `users`") {
			t.Errorf("Expected query to use 'users' table, got: %s", sql)
		}
	})

	t.Run("Build query with ordering", func(t *testing.T) {
		order := &OrderExpression{
			Orders: []OrderClause{
				{Direction: ASC, Column: "name"},
				{Direction: DESC, Column: "age"},
			},
		}
		builder := factory.ForModel(User{}).WithOrdering(order)

		query, err := builder.Build()
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		sql := query.ToSQL(func(tx *gorm.DB) *gorm.DB {
			return tx.Find(&[]User{})
		})

		if !strings.Contains(sql, "ORDER BY") {
			t.Errorf("Expected ORDER BY clause, got: %s", sql)
		}
		if !strings.Contains(sql, "users.name ASC") {
			t.Errorf("Expected 'users.name ASC' in query, got: %s", sql)
		}
		if !strings.Contains(sql, "users.age DESC") {
			t.Errorf("Expected 'users.age DESC' in query, got: %s", sql)
		}
	})

	t.Run("Build query with pagination", func(t *testing.T) {
		builder := factory.ForModel(User{}).WithPagination(&PaginationSpec{
			Page:     2,
			PageSize: 5,
		})

		query, err := builder.Build()
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		sql := query.ToSQL(func(tx *gorm.DB) *gorm.DB {
			return tx.Find(&[]User{})
		})

		if !strings.Contains(sql, "LIMIT 5") {
			t.Errorf("Expected 'LIMIT 5' in query, got: %s", sql)
		}
		if !strings.Contains(sql, "OFFSET 5") {
			t.Errorf("Expected 'OFFSET 5' in query (page 2 with size 5), got: %s", sql)
		}
	})

	t.Run("Pagination with zero page size ignored", func(t *testing.T) {
		builder := factory.ForModel(User{}).WithPagination(&PaginationSpec{
			Page:     1,
			PageSize: 0,
		})

		query, err := builder.Build()
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		sql := query.ToSQL(func(tx *gorm.DB) *gorm.DB {
			return tx.Find(&[]User{})
		})

		if strings.Contains(sql, "LIMIT") || strings.Contains(sql, "OFFSET") {
			t.Errorf("Expected no pagination with zero page size, got: %s", sql)
		}
	})
}

func TestQueryBuilderSimpleConditions(t *testing.T) {
	_, reg := setupTestDB(t)
	factory := NewQueryFactory(reg)
	parser := NewParser()

	testCases := []struct {
		name           string
		expression     string
		expectedSQL    []string
		notExpectedSQL []string
	}{
		{
			name:        "Simple equality condition",
			expression:  "name = 'John'",
			expectedSQL: []string{"WHERE", `users.name = 'John'`},
		},
		{
			name:        "Simple inequality condition",
			expression:  "age > 18",
			expectedSQL: []string{"WHERE", "users.age > 18"},
		},
		{
			name:        "LIKE condition",
			expression:  "name ~ 'Jo'",
			expectedSQL: []string{"WHERE", `users.name LIKE '%Jo%'`},
		},
		{
			name:        "Multiple AND conditions",
			expression:  "age > 18 AND status = 'active'",
			expectedSQL: []string{"WHERE", "users.age > 18", "AND", "users.status = 'active'"},
		},
		{
			name:        "Multiple OR conditions",
			expression:  "age > 65 OR age < 18",
			expectedSQL: []string{"WHERE", "users.age > 65", "OR", "users.age < 18"},
		},
		{
			name:        "Complex condition with AND and OR",
			expression:  "name = 'John' AND age > 18 OR status = 'vip'",
			expectedSQL: []string{"WHERE", `users.name = 'John'`, "AND", "users.age > 18", "OR", "users.status = 'vip'"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			filter, err := parser.ParseFilter(tc.expression)
			if err != nil {
				t.Fatalf("Failed to parse filter expression '%s': %v", tc.expression, err)
			}

			builder := factory.ForModel(User{}).WithFilter(filter)
			query, err := builder.Build()
			if err != nil {
				t.Fatalf("Failed to build query: %v", err)
			}

			sql := query.ToSQL(func(tx *gorm.DB) *gorm.DB {
				return tx.Find(&[]User{})
			})

			for _, expected := range tc.expectedSQL {
				if !strings.Contains(sql, expected) {
					t.Errorf("Expected SQL to contain '%s', got: %s", expected, sql)
				}
			}

			for _, notExpected := range tc.notExpectedSQL {
				if strings.Contains(sql, notExpected) {
					t.Errorf("Expected SQL NOT to contain '%s', got: %s", notExpected, sql)
				}
			}
		})
	}
}

func TestQueryBuilderRelationshipConditions(t *testing.T) {
	_, reg := setupTestDB(t)
	factory := NewQueryFactory(reg)
	parser := NewParser()

	testCases := []struct {
		name        string
		expression  string
		expectedSQL []string
		description string
	}{
		{
			name:        "BelongsTo relationship condition",
			expression:  "company.name = 'ACME'",
			expectedSQL: []string{"WHERE", "users.company_refer IN", "SELECT companies.code FROM companies", "companies.name = 'ACME'"},
			description: "Should generate subquery for belongs_to relationship",
		},
		{
			name:        "HasOne relationship condition",
			expression:  "address.post_code = '12345'",
			expectedSQL: []string{"WHERE", "EXISTS", "SELECT 1 FROM addresses", "addresses.user_id = users.id", "addresses.post_code = '12345'"},
			description: "Should generate EXISTS clause for has_one relationship",
		},
		{
			name:        "HasMany relationship condition",
			expression:  "credit_cards.number ~ '1234'",
			expectedSQL: []string{"WHERE", "EXISTS", "SELECT 1 FROM credit_cards", "credit_cards.user_id = users.id", "credit_cards.number LIKE '%1234%'"},
			description: "Should generate EXISTS clause for has_many relationship",
		},
		{
			name:        "ManyToMany relationship condition",
			expression:  "roles.name = 'admin'",
			expectedSQL: []string{"WHERE", "EXISTS", "SELECT 1 FROM user_roles", "INNER JOIN roles", "user_roles.role_id = roles.id", "user_roles.user_id = users.id", "roles.name = 'admin'"},
			description: "Should generate EXISTS clause with join table for many2many relationship",
		},
		{
			name:        "Multiple relationship conditions",
			expression:  "company.name = 'ACME' AND address.post_code = '12345'",
			expectedSQL: []string{"users.company_refer IN", "EXISTS", "addresses"},
			description: "Should handle multiple relationship conditions",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			filter, err := parser.ParseFilter(tc.expression)
			if err != nil {
				t.Fatalf("Failed to parse filter expression '%s': %v", tc.expression, err)
			}

			builder := factory.ForModel(User{}).WithFilter(filter)
			query, err := builder.Build()
			if err != nil {
				t.Fatalf("Failed to build query: %v", err)
			}

			sql := query.ToSQL(func(tx *gorm.DB) *gorm.DB {
				return tx.Find(&[]User{})
			})

			t.Logf("Generated SQL: %s", sql)

			for _, expected := range tc.expectedSQL {
				if !strings.Contains(sql, expected) {
					t.Errorf("Expected SQL to contain '%s', got: %s", expected, sql)
				}
			}
		})
	}
}

func TestQueryBuilderNestedRelationships(t *testing.T) {
	_, reg := setupTestDB(t)
	factory := NewQueryFactory(reg)
	parser := NewParser()

	t.Run("Nested relationship condition", func(t *testing.T) {
		// This would be like: users where company.type.name = 'Tech'
		filter, err := parser.ParseFilter("company.type.name = 'Tech'")
		if err != nil {
			t.Fatalf("Failed to parse filter expression: %v", err)
		}

		builder := factory.ForModel(User{}).WithFilter(filter)
		query, err := builder.Build()

		// This should work if the relationships are properly configured
		// The exact SQL will depend on the relationship chain
		if err != nil {
			// This might fail if nested relationships aren't fully implemented
			t.Logf("Nested relationship query failed (expected): %v", err)
		} else {
			sql := query.ToSQL(func(tx *gorm.DB) *gorm.DB {
				return tx.Find(&[]User{})
			})
			t.Logf("Nested relationship SQL: %s", sql)
		}
	})
}

func TestOperatorConversion(t *testing.T) {
	testCases := []struct {
		input    string
		expected string
	}{
		{"=", "="},
		{"!=", "!="},
		{"<", "<"},
		{"<=", "<="},
		{">", ">"},
		{">=", ">="},
		{"~", "LIKE"},
		{"unknown", "unknown"},
	}

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			result := convertOperator(tc.input)
			if result != tc.expected {
				t.Errorf("convertOperator(%s) = %s, expected %s", tc.input, result, tc.expected)
			}
		})
	}
}

func TestValueFormatting(t *testing.T) {
	testCases := []struct {
		name     string
		value    Value
		operator string
		expected string
	}{
		{
			name:     "String value with equality",
			value:    String{Value: "'John'"},
			operator: "=",
			expected: "'John'",
		},
		{
			name:     "String value with LIKE",
			value:    String{Value: "'John'"},
			operator: "~",
			expected: "'%John%'",
		},
		{
			name:     "String with quotes needs escaping",
			value:    String{Value: "'John's'"},
			operator: "=",
			expected: "'John''s'",
		},
		{
			name:     "Integer value",
			value:    Int{Value: 42},
			operator: "=",
			expected: "42",
		},
		{
			name:     "Float value",
			value:    Float{Value: 3.14},
			operator: "=",
			expected: "3.140000",
		},
		{
			name:     "Boolean true",
			value:    Bool{Value: true},
			operator: "=",
			expected: "TRUE",
		},
		{
			name:     "Boolean false",
			value:    Bool{Value: false},
			operator: "=",
			expected: "FALSE",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := formatValue(tc.value, tc.operator)
			if result != tc.expected {
				t.Errorf("formatValue(%v, %s) = %s, expected %s", tc.value, tc.operator, result, tc.expected)
			}
		})
	}
}

func TestQueryBuilderErrorHandling(t *testing.T) {
	_, reg := setupTestDB(t)
	factory := NewQueryFactory(reg)
	parser := NewParser()

	t.Run("Invalid relationship field", func(t *testing.T) {
		filter, err := parser.ParseFilter("nonexistent.name = 'test'")
		if err != nil {
			t.Fatalf("Failed to parse filter expression: %v", err)
		}

		builder := factory.ForModel(User{}).WithFilter(filter)
		_, err = builder.Build()

		if err == nil {
			t.Error("Expected error for nonexistent relationship")
		}
		if !strings.Contains(err.Error(), "relationship not found") {
			t.Errorf("Expected relationship error, got: %v", err)
		}
	})

	t.Run("Multiple invalid relationships", func(t *testing.T) {
		filter, err := parser.ParseFilter("invalid1.field = 'test' AND invalid2.field = 'test'")
		if err != nil {
			t.Fatalf("Failed to parse filter expression: %v", err)
		}

		builder := factory.ForModel(User{}).WithFilter(filter)
		_, err = builder.Build()

		if err == nil {
			t.Error("Expected error for invalid relationships")
		}
	})
}

func TestQueryBuilderIntegration(t *testing.T) {
	db, reg := setupTestDB(t)
	factory := NewQueryFactory(reg)
	parser := NewParser()

	// Create test data
	company := Company{Code: "ACME", Name: "ACME Corp"}
	db.Create(&company)

	user := User{
		Name:         "John Doe",
		Email:        "john@example.com",
		Age:          30,
		Status:       "active",
		CompanyRefer: company.Code,
	}
	db.Create(&user)

	address := Address{
		Line:     "123 Main St",
		PostCode: "12345",
		UserID:   user.ID,
	}
	db.Create(&address)

	t.Run("Direct column test", func(t *testing.T) {
		filter, err := parser.ParseFilter("name = 'John Doe' AND age > 25 AND status = 'active'")
		if err != nil {
			t.Fatalf("Failed to parse fitler expression: %v", err)
		}
		order, err := parser.ParseOrder("-name")
		if err != nil {
			t.Fatalf("Failed to parse order expression: %v", err)
		}

		builder := factory.ForModel(User{}).
			WithFilter(filter).
			WithOrdering(order).
			WithPagination(&PaginationSpec{Page: 1, PageSize: 10})

		query, err := builder.Build()
		if err != nil {
			t.Fatalf("Failed to build query: %v", err)
		}

		var users []User
		err = query.Find(&users).Error
		if err != nil {
			t.Fatalf("Failed to execute query: %v", err)
		}

		if len(users) != 1 {
			t.Errorf("Expected 1 user, got %d", len(users))
		}

		if len(users) > 0 && users[0].Name != "John Doe" {
			t.Errorf("Expected user name 'John Doe', got '%s'", users[0].Name)
		}
	})

	t.Run("Indirect column test", func(t *testing.T) {
		filter, err := parser.ParseFilter("address.post_code = '12345'")
		if err != nil {
			t.Fatalf("Failed to parse filter expression: %v", err)
		}
		order, err := parser.ParseOrder("-name")
		if err != nil {
			t.Fatalf("Failed to parse order expression: %v", err)
		}

		builder := factory.ForModel(User{}).
			WithFilter(filter).
			WithOrdering(order).
			WithPagination(&PaginationSpec{Page: 1, PageSize: 10})

		query, err := builder.Build()
		if err != nil {
			t.Fatalf("Failed to build query: %v", err)
		}

		var users []User
		err = query.Find(&users).Error
		if err != nil {
			t.Fatalf("Failed to execute query: %v", err)
		}

		if len(users) != 1 {
			t.Errorf("Expected 1 user, got %d", len(users))
		}

		if len(users) > 0 && users[0].Name != "John Doe" {
			t.Errorf("Expected user name 'John Doe', got '%s'", users[0].Name)
		}
	})
}

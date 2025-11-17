package dynamicquery

import (
	"reflect"
	"testing"
	"time"
)

func TestValidator(t *testing.T) {
	_, reg := setupTestDB(t)
	validator := NewValidator(reg)

	tests := []struct {
		name        string
		model       any
		condition   Condition
		expectError bool
		errorField  ValidationField
		errorMsg    string
	}{
		{
			name:  "valid string column",
			model: User{},
			condition: Condition{
				ColumnPath: []string{"name"},
				Operator:   "=",
				Value:      String{Value: "'john'"},
			},
			expectError: false,
		},
		{
			name:  "valid relationship traversal",
			model: User{},
			condition: Condition{
				ColumnPath: []string{"company", "name"},
				Operator:   "=",
				Value:      String{Value: "'acme'"},
			},
			expectError: false,
		},
		{
			name:  "valid many-to-many relationship",
			model: User{},
			condition: Condition{
				ColumnPath: []string{"roles", "name"},
				Operator:   "=",
				Value:      String{Value: "'admin'"},
			},
			expectError: false,
		},
		{
			name:  "valid numeric comparison",
			model: User{},
			condition: Condition{
				ColumnPath: []string{"age"},
				Operator:   ">",
				Value:      Int{Value: 5},
			},
			expectError: false,
		},
		{
			name:  "valid like operator on string",
			model: User{},
			condition: Condition{
				ColumnPath: []string{"email"},
				Operator:   "~",
				Value:      String{Value: "'gmail.com'"},
			},
			expectError: false,
		},
		{
			name:  "invalid column name",
			model: User{},
			condition: Condition{
				ColumnPath: []string{"nonexistent"},
				Operator:   "=",
				Value:      String{Value: "'value'"},
			},
			expectError: true,
			errorField:  ErrorColumn,
		},
		{
			name:  "invalid relationship",
			model: User{},
			condition: Condition{
				ColumnPath: []string{"invalidrel", "name"},
				Operator:   "=",
				Value:      String{Value: "'value'"},
			},
			expectError: true,
			errorField:  ErrorRelation,
		},
		{
			name:  "invalid operator for string",
			model: User{},
			condition: Condition{
				ColumnPath: []string{"name"},
				Operator:   ">",
				Value:      String{Value: "'john'"},
			},
			expectError: true,
			errorField:  ErrorOperator,
		},
		{
			name:  "invalid operator for boolean",
			model: User{},
			condition: Condition{
				ColumnPath: []string{"name"},
				Operator:   ">",
				Value:      Bool{Value: true},
			},
			expectError: true,
			errorField:  ErrorOperator,
		},
		{
			name:  "type mismatch - string vs int",
			model: User{},
			condition: Condition{
				ColumnPath: []string{"name"},
				Operator:   "=",
				Value:      Int{Value: 123},
			},
			expectError: true,
			errorField:  ErrorValueType,
		},
		{
			name:  "type mismatch - int vs string",
			model: User{},
			condition: Condition{
				ColumnPath: []string{"age"},
				Operator:   "=",
				Value:      String{Value: "'not_a_number'"},
			},
			expectError: true,
			errorField:  ErrorValueType,
		},
		{
			name:  "deep relationship traversal",
			model: CreditCard{},
			condition: Condition{
				ColumnPath: []string{"user", "company", "name"},
				Operator:   "=",
				Value:      String{Value: "'acme'"},
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filter := &FilterExpression{
				OrClauses: []AndClause{
					{
						Conditions: []Condition{tt.condition},
					},
				},
			}

			err := validator.ValidateFilter(tt.model, filter)

			if tt.expectError {
				if err == nil {
					t.Fatal("Expected validation error but got none")
				}
				if validationErr, ok := err.(ValidationError); ok {
					if validationErr.Field != tt.errorField {
						t.Errorf("Expected error field '%s', got '%s'", tt.errorField, validationErr.Field)
					}
				} else {
					t.Errorf("Expected ValidationError, got %T: %v", err, err)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected validation error: %v", err)
				}
			}
		})
	}
}

func TestGetValidOperators(t *testing.T) {
	tests := []struct {
		name        string
		goType      reflect.Type
		expectedOps []string
	}{
		{
			name:        "string type",
			goType:      reflect.TypeOf(""),
			expectedOps: []string{"=", "!=", "~"},
		},
		{
			name:        "int type",
			goType:      reflect.TypeOf(0),
			expectedOps: []string{"=", "!=", "<", "<=", ">", ">="},
		},
		{
			name:        "int64 type",
			goType:      reflect.TypeOf(int64(0)),
			expectedOps: []string{"=", "!=", "<", "<=", ">", ">="},
		},
		{
			name:        "float32 type",
			goType:      reflect.TypeOf(float32(0)),
			expectedOps: []string{"=", "!=", "<", "<=", ">", ">="},
		},
		{
			name:        "float64 type",
			goType:      reflect.TypeOf(float64(0)),
			expectedOps: []string{"=", "!=", "<", "<=", ">", ">="},
		},
		{
			name:        "bool type",
			goType:      reflect.TypeOf(true),
			expectedOps: []string{"=", "!="},
		},
		{
			name:        "struct -> time.Time type",
			goType:      reflect.TypeOf(time.Time{}),
			expectedOps: []string{"=", "!=", "<", "<=", ">", ">="},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ops := getValidOperators(tt.goType)
			if len(ops) != len(tt.expectedOps) {
				t.Errorf("Expected %d operators, got %d", len(tt.expectedOps), len(ops))
				return
			}
			for i, op := range ops {
				if op != tt.expectedOps[i] {
					t.Errorf("Expected operator '%s' at index %d, got '%s'", tt.expectedOps[i], i, op)
				}
			}
		})
	}
}

func TestTypesCompatible(t *testing.T) {
	tests := []struct {
		name     string
		expected reflect.Kind
		actual   reflect.Kind
		want     bool
	}{
		{
			name:     "exact match string",
			expected: reflect.String,
			actual:   reflect.String,
			want:     true,
		},
		{
			name:     "exact match int",
			expected: reflect.Int,
			actual:   reflect.Int,
			want:     true,
		},
		{
			name:     "int compatibility",
			expected: reflect.Int,
			actual:   reflect.Int32,
			want:     true,
		},
		{
			name:     "int64 compatibility",
			expected: reflect.Int64,
			actual:   reflect.Int,
			want:     true,
		},
		{
			name:     "float compatibility",
			expected: reflect.Float64,
			actual:   reflect.Float32,
			want:     true,
		},
		{
			name:     "compatible int to float",
			expected: reflect.Float64,
			actual:   reflect.Int,
			want:     true,
		},
		{
			name:     "incompatible float to int",
			expected: reflect.Int,
			actual:   reflect.Float64,
			want:     false,
		},
		{
			name:     "incompatible string vs int",
			expected: reflect.String,
			actual:   reflect.Int,
			want:     false,
		},
		{
			name:     "incompatible bool vs string",
			expected: reflect.Bool,
			actual:   reflect.String,
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := typesCompatible(tt.expected, tt.actual)
			if got != tt.want {
				t.Errorf("typesCompatible(%v, %v) = %v, want %v", tt.expected, tt.actual, got, tt.want)
			}
		})
	}
}

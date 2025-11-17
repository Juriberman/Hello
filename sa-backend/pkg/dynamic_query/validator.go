package dynamicquery

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"
)

type Validator struct {
	reg *Registry
}

func NewValidator(reg *Registry) *Validator {
	return &Validator{reg: reg}
}

func (v *Validator) ValidateFilter(model any, filter *FilterExpression) error {
	startModel := v.reg.GetModelType(model)

	for _, andClause := range filter.OrClauses {
		for _, cond := range andClause.Conditions {
			err := v.validateCondition(startModel, &cond)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func (v *Validator) ValidateOrder(model any, order *OrderExpression) error {
	modelType := v.reg.GetModelType(model)

	for _, order := range order.Orders {
		err := v.validateOrderSpec(modelType, &order)
		if err != nil {
			return err
		}
	}

	return nil
}

type ValidationField string

const (
	ErrorRelation  ValidationField = "relation"
	ErrorColumn    ValidationField = "column"
	ErrorOperator  ValidationField = "operator"
	ErrorValueType ValidationField = "value_type"
)

type ValidationError struct {
	Field      ValidationField
	Message    string
	Column     string
	Value      any
	ColumnPath []string // full path like ["roles", "name"]
	ModelType  string   // current model being validated
}

func (ve ValidationError) Error() string {
	path := strings.Join(ve.ColumnPath, ".")
	if path == "" {
		path = ve.Column
	}
	return fmt.Sprintf("validation error in %s at '%s' (model: %s): %s",
		ve.Field, path, ve.ModelType, ve.Message)
}

type validationContext struct {
	condition  *Condition
	columnPath []string
	modelChain []reflect.Type
}

func (ctx *validationContext) CurrentModel() reflect.Type {
	return ctx.modelChain[len(ctx.modelChain)-1]
}

func (ctx *validationContext) CurrentColumn() string {
	return ctx.columnPath[len(ctx.columnPath)-1]
}

func (ctx *validationContext) MakeError(field ValidationField, message string, value any) ValidationError {
	return ValidationError{
		Field:      field,
		Message:    message,
		Value:      value,
		Column:     ctx.CurrentColumn(),
		ModelType:  ctx.CurrentModel().Name(),
		ColumnPath: ctx.columnPath,
	}
}

func (ctx *validationContext) IsCircular(model reflect.Type) bool {
	// for i := 0; i < len(ctx.modelChain); i++ {
	// 	if ctx.modelChain[i] == model {
	// 		return true
	// 	}
	// }
	return false
}

func (v *Validator) validateCondition(startModel reflect.Type, cond *Condition) error {
	ctx := validationContext{
		condition:  cond,
		columnPath: []string{},
		modelChain: []reflect.Type{startModel},
	}

	for i, col := range cond.ColumnPath {
		ctx.columnPath = append(ctx.columnPath, col)
		isLast := i == len(cond.ColumnPath)-1

		if isLast {
			err := v.validateColumn(&ctx)
			if err != nil {
				return err
			}
		} else {
			nextModel, err := v.validateRelation(&ctx)
			if err != nil {
				return err
			}
			if ctx.IsCircular(nextModel) {
				return ctx.MakeError(ErrorRelation, "circular relationship is not allowed", nil)
			}
			ctx.modelChain = append(ctx.modelChain, nextModel)
		}
	}

	return nil
}

func (v *Validator) validateColumn(ctx *validationContext) error {
	// 1. validate column exists
	inf, ok := v.reg.GetColumnInfo(ctx.CurrentModel(), ctx.CurrentColumn())
	if !ok {
		return ctx.MakeError(ErrorColumn, "column does not exist", nil)
	}

	// 2. validate operator is supported
	validOps := getValidOperators(inf.GoType)
	if !slices.Contains(validOps, ctx.condition.Operator) {
		msg := fmt.Sprintf("operator '%s' is not valid for type %s", ctx.condition.Operator, inf.GoType.String())
		return ctx.MakeError(ErrorOperator, msg, nil)
	}

	// 3. validate value type against column type
	expectedKind := inf.GoType.Kind()
	actualKind, actualValue := ctx.condition.Value.value()
	if !typesCompatible(expectedKind, actualKind) {
		msg := fmt.Sprintf("value type %s does not match column type %s", actualKind.String(), expectedKind.String())
		return ctx.MakeError(ErrorValueType, msg, actualValue)
	}

	return nil
}

func (v *Validator) validateRelation(ctx *validationContext) (reflect.Type, error) {
	rel, ok := v.reg.GetRelationship(ctx.CurrentModel(), ctx.CurrentColumn())
	if !ok {
		msg := "relationship not found"
		return nil, ctx.MakeError(ErrorRelation, msg, nil)
	}

	return rel.TargetModel, nil
}

func (v *Validator) validateOrderSpec(model reflect.Type, order *OrderClause) error {
	ctx := validationContext{
		columnPath: []string{order.Column},
		modelChain: []reflect.Type{model},
	}

	_, ok := v.reg.GetColumnInfo(ctx.CurrentModel(), ctx.CurrentColumn())
	if !ok {
		return ctx.MakeError(ErrorColumn, "column does not exist", nil)
	}

	return nil
}

func getValidOperators(goType reflect.Type) []string {
	switch goType.Kind() {
	case reflect.String:
		return []string{"=", "!=", "~"} // equal, not equal, like
	case reflect.Uint, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Float32, reflect.Float64:
		return []string{"=", "!=", "<", "<=", ">", ">="} // all comparison operators
	case reflect.Bool:
		return []string{"=", "!="} // only equality for booleans
	case reflect.Struct:
		switch goType {
		case reflect.TypeOf(time.Time{}):
			return []string{"=", "!=", "<", "<=", ">", ">="} // all comparison operators
		}
	}
	return []string{"=", "!="} // default to equality only
}

var intKinds = map[reflect.Kind]bool{
	reflect.Int: true, reflect.Int8: true, reflect.Int16: true,
	reflect.Int32: true, reflect.Int64: true,
	reflect.Uint: true, reflect.Uint8: true, reflect.Uint16: true,
	reflect.Uint32: true, reflect.Uint64: true,
}

var floatKinds = map[reflect.Kind]bool{
	reflect.Float32: true, reflect.Float64: true,
}

func typesCompatible(expected, actual reflect.Kind) bool {
	if expected == actual {
		return true
	}

	// treat struct as string for now...
	if expected == reflect.Struct {
		return actual == reflect.String
	}

	// allow numeric conversion only int to float
	if floatKinds[expected] && (intKinds[actual] || floatKinds[actual]) {
		return true
	}

	if intKinds[expected] && intKinds[actual] {
		return true
	}

	return false
}

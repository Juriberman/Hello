package dynamicquery

import (
	"fmt"
	"reflect"
	"strings"

	"gorm.io/gorm"
)

type PaginationSpec struct {
	Page     int
	PageSize int
}

type QueryOption struct {
	Filter     *FilterExpression
	Order      *OrderExpression
	Pagination *PaginationSpec
}

type QueryFactory struct {
	tx        *gorm.DB
	reg       *Registry
	validator *Validator
}

func NewQueryFactory(reg *Registry) *QueryFactory {
	return &QueryFactory{
		reg:       reg,
		validator: NewValidator(reg),
	}
}

type QueryBuilder struct {
	builder    *QueryFactory
	modelType  reflect.Type
	tableName  string
	filter     *FilterExpression
	order      *OrderExpression
	pagination *PaginationSpec
}

func (f *QueryFactory) GetTransaction() *gorm.DB {
	if f.tx != nil {
		return f.tx
	}
	return f.reg.GetDB()
}

// WithTx returns new instance of QueryFactory with provided tx
func (f *QueryFactory) WithTx(tx *gorm.DB) *QueryFactory {
	return &QueryFactory{
		tx:        tx,
		reg:       f.reg,
		validator: f.validator,
	}
}

func (qb *QueryFactory) ForModel(model any) *QueryBuilder {
	modelType := qb.reg.GetModelType(model)
	tableName := qb.reg.GetTableName(modelType)

	return &QueryBuilder{
		builder:   qb,
		modelType: modelType,
		tableName: tableName,
	}
}

func (b *QueryBuilder) WithFilter(filter *FilterExpression) *QueryBuilder {
	b.filter = filter
	return b
}

func (b *QueryBuilder) WithOrdering(order *OrderExpression) *QueryBuilder {
	b.order = order
	return b
}

func (b *QueryBuilder) WithPagination(pagination *PaginationSpec) *QueryBuilder {
	b.pagination = pagination
	return b
}

func (b *QueryBuilder) Build() (*gorm.DB, error) {
	query := b.builder.GetTransaction().Table(b.tableName)

	// apply filter
	if b.filter != nil {
		if err := b.builder.validator.ValidateFilter(b.modelType, b.filter); err != nil {
			return nil, err
		}

		subQuery, err := b.buildCondition(b.filter)
		if err != nil {
			return nil, fmt.Errorf("failed to build condition: %w", err)
		}

		query = query.Where(subQuery)
	}

	// apply ordering
	if b.order != nil {
		for _, order := range b.order.Orders {
			if err := b.builder.validator.ValidateOrder(b.modelType, b.order); err != nil {
				return nil, err
			}

			orderClause := fmt.Sprintf("%s.%s %s", b.tableName, order.Column, order.Direction.ToSQL())
			query = query.Order(orderClause)
		}
	}

	// apply pagination
	if b.pagination != nil && b.pagination.PageSize > 0 {
		offset := (b.pagination.Page - 1) * b.pagination.PageSize
		query = query.Offset(offset).Limit(b.pagination.PageSize)
	}

	return query, nil
}

type ConditionGroup struct {
	model      reflect.Type
	chain      []*RelationshipInfo
	conditions []*Condition
}

func (b *QueryBuilder) buildCondition(filter *FilterExpression) (string, error) {
	var orClauses []string

	// grouping condition by their path
	for _, andClauses := range filter.OrClauses {
		groupByPath := make(map[string]*ConditionGroup)
		var groups []*ConditionGroup

		for _, condition := range andClauses.Conditions {
			path := ""
			if len(condition.ColumnPath) > 1 {
				path = strings.Join(condition.ColumnPath[:len(condition.ColumnPath)-1], ".")
			}

			group, exists := groupByPath[path]
			if !exists {
				var err error
				group, err = b.makeConditionGroup(&condition)
				if err != nil {
					return "", err
				}
				groups = append(groups, group)
				groupByPath[path] = group
			}

			group.conditions = append(group.conditions, &condition)
		}

		var andClauses []string
		for _, group := range groups {
			sql, err := b.buildRelationshipCondition(group)
			if err != nil {
				return "", err
			}
			andClauses = append(andClauses, sql)
		}

		orClauses = append(orClauses, strings.Join(andClauses, " AND "))
	}

	return strings.Join(orClauses, " OR "), nil
}

func (b *QueryBuilder) makeConditionGroup(condition *Condition) (*ConditionGroup, error) {
	currentModel := b.modelType
	var relationshipChain []*RelationshipInfo

	// build the relationship chain (excluding the final column)
	for i := 0; i < len(condition.ColumnPath)-1; i++ {
		relationField := condition.ColumnPath[i]

		rel, ok := b.builder.reg.GetRelationship(currentModel, relationField)
		if !ok {
			return nil, fmt.Errorf("relationship %s not found on model %s", relationField, currentModel.Name())
		}

		relationshipChain = append(relationshipChain, rel)
		currentModel = rel.TargetModel
	}

	return &ConditionGroup{
		model:      currentModel,
		chain:      relationshipChain,
		conditions: []*Condition{},
	}, nil
}

func (b *QueryBuilder) buildRelationshipCondition(group *ConditionGroup) (string, error) {
	currentModel := group.model
	finalTableName := b.builder.reg.GetTableName(currentModel)
	var conditionClauses []string

	for _, condition := range group.conditions {
		// the final element is the actual column
		finalColumn := condition.ColumnPath[len(condition.ColumnPath)-1]

		operator := convertOperator(condition.Operator)
		value := formatValue(condition.Value, condition.Operator)

		conditionClause := fmt.Sprintf("%s.%s %s %s", finalTableName, finalColumn, operator, value)
		conditionClauses = append(conditionClauses, conditionClause)
	}

	currentCondition := strings.Join(conditionClauses, " AND ")
	currentTable := finalTableName

	// work backwards through the relationship chain
	for i := len(group.chain) - 1; i >= 0; i-- {
		rel := group.chain[i]

		var parentTable string
		if i == 0 {
			parentTable = b.tableName
		} else {
			parentTable = b.builder.reg.GetTableName(group.chain[i-1].TargetModel)
		}

		switch rel.Type {
		case BelongsTo:
			currentCondition = fmt.Sprintf(
				"%s.%s IN (SELECT %s.%s FROM %s WHERE %s)",
				parentTable,
				rel.ForeignKey,
				currentTable,
				rel.References,
				currentTable,
				currentCondition,
			)

		case HasOne, HasMany:
			currentCondition = fmt.Sprintf(
				"EXISTS (SELECT 1 FROM %s WHERE %s.%s = %s.%s AND %s)",
				currentTable,
				currentTable,
				rel.ForeignKey,
				parentTable,
				rel.References,
				currentCondition,
			)

		case Many2Many:
			currentCondition = fmt.Sprintf(
				"EXISTS (SELECT 1 FROM %s INNER JOIN %s ON %s.%s = %s.%s WHERE %s.%s = %s.%s AND %s)",
				rel.JoinTable,
				currentTable,
				rel.JoinTable,
				rel.JoinReferences,
				currentTable,
				rel.References,
				rel.JoinTable,
				rel.JoinForeignKey,
				parentTable,
				rel.References,
				currentCondition,
			)
		}

		currentTable = parentTable
	}

	return currentCondition, nil
}

func convertOperator(op string) string {
	switch op {
	case "=":
		return "="
	case "!=":
		return "!="
	case "<":
		return "<"
	case "<=":
		return "<="
	case ">":
		return ">"
	case ">=":
		return ">="
	case "~":
		return "LIKE"
	default:
		return op
	}
}

func formatValue(val Value, operator string) string {
	kind, value := val.value()

	switch kind {
	case reflect.String:
		strVal := value.(string)
		if operator == "~" {
			// for LIKE operator, wrap with %
			return fmt.Sprintf("'%%%s%%'", strings.ReplaceAll(strVal, "'", "''"))
		}
		return fmt.Sprintf("'%s'", strings.ReplaceAll(strVal, "'", "''"))

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return fmt.Sprintf("%d", value)

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return fmt.Sprintf("%d", value)

	case reflect.Float32, reflect.Float64:
		return fmt.Sprintf("%f", value)

	case reflect.Bool:
		if value.(bool) {
			return "TRUE"
		}
		return "FALSE"
	}

	return fmt.Sprintf("'%v'", value)
}

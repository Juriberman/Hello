package dynamicquery

import (
	"reflect"

	"gorm.io/gorm"
)

type Registry struct {
	db      *gorm.DB
	nameMap map[string]reflect.Type
	colDis  *ColumnDiscovery
	relDis  *RelationshipDiscovery
}

func NewRegistry(db *gorm.DB, models []any) (*Registry, error) {
	r := &Registry{
		db: db,
	}

	nameMap := make(map[string]reflect.Type, len(models))
	for _, model := range models {
		modelType := r.GetModelType(model)
		nameMap[r.GetTableName(modelType)] = modelType
	}
	r.nameMap = nameMap

	colDis, err := NewColumnDiscovery(r, models)
	if err != nil {
		return nil, err
	}
	r.colDis = colDis

	relDis, err := NewRelationshipDiscovery(r, models)
	if err != nil {
		return nil, err
	}
	r.relDis = relDis

	return r, nil
}

// GetAvailableColumns
func (r *Registry) GetAvailableColumns(model any) (map[string]*ColumnInfo, bool) {
	return r.colDis.GetAvailableColumns(model)
}

// GetColumnInfo
func (r *Registry) GetColumnInfo(model any, columnName string) (*ColumnInfo, bool) {
	return r.colDis.GetColumnInfo(model, columnName)
}

// GetRelationships
func (r *Registry) GetRelationships(model any) (map[string]*RelationshipInfo, bool) {
	return r.relDis.GetRelationships(model)
}

// GetRelationship
func (r *Registry) GetRelationship(model any, fieldName string) (*RelationshipInfo, bool) {
	return r.relDis.GetRelationship(model, fieldName)
}

// GetDB gets the underying gorm database instance
func (r *Registry) GetDB() *gorm.DB {
	return r.db
}

// getColumnName gets the column name from field name
func (r *Registry) GetColumnName(fieldName string) string {
	return r.db.NamingStrategy.ColumnName("", fieldName)
}

// getTableName gets the table name for a model type
func (r *Registry) GetTableName(modelType reflect.Type) string {
	return r.db.NamingStrategy.TableName(modelType.Name())
}

// getModelType returns the base type by unpacking pointers and slices
func (r *Registry) GetModelType(model any) reflect.Type {
	modelType, ok := model.(reflect.Type)
	if !ok {
		modelType = reflect.TypeOf(model)
	}
	for modelType.Kind() == reflect.Ptr || modelType.Kind() == reflect.Slice {
		modelType = modelType.Elem()
	}
	return modelType
}

package dynamicquery

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"

	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

type ColumnInfo struct {
	Name         string
	DatabaseType string
	GoType       reflect.Type
	Nullable     bool
}

type ColumnDiscovery struct {
	reg   *Registry
	cache sync.Map // reflect.Type -> map[string]*ColumnInfo (model_type -> field_name -> ColumnInfo)
}

// NewColumnDiscovery introspect all the models eagerly
// not support resource on demand yet
func NewColumnDiscovery(reg *Registry, models []any) (*ColumnDiscovery, error) {
	cd := &ColumnDiscovery{
		reg:   reg,
		cache: sync.Map{},
	}

	for _, model := range models {
		if err := cd.loadSchema(model); err != nil {
			return nil, fmt.Errorf("failed to load schema for model %v: %w", reg.GetModelType(model).Name(), err)
		}
	}

	return cd, nil
}

func (cd *ColumnDiscovery) GetAvailableColumns(model any) (map[string]*ColumnInfo, bool) {
	modelType := cd.reg.GetModelType(model)
	if cols, ok := cd.cache.Load(modelType); ok {
		return cols.(map[string]*ColumnInfo), true
	}
	return nil, false
}

func (cd *ColumnDiscovery) GetColumnInfo(model any, columnName string) (*ColumnInfo, bool) {
	if cols, exists := cd.GetAvailableColumns(model); exists {
		col, found := cols[columnName]
		return col, found
	}
	return nil, false
}

// loadSchema uses GORM's Migrator to discover column information
func (cd *ColumnDiscovery) loadSchema(model any) error {
	modelType := cd.reg.GetModelType(model)
	if _, exists := cd.cache.Load(modelType); exists {
		return nil
	}

	stmt := &gorm.Statement{DB: cd.reg.GetDB()}
	err := stmt.Parse(model)
	if err != nil {
		return fmt.Errorf("failed to parse model schema: %w", err)
	}

	columns := make(map[string]*ColumnInfo)

	// get column types using GORM's migrator
	for _, field := range stmt.Schema.Fields {
		if field.DBName == "" {
			continue // skip non-database fields
		}

		columnInfo := &ColumnInfo{
			Name:     field.DBName,
			GoType:   field.IndirectFieldType, // use actual Go type
			Nullable: !field.PrimaryKey,
		}

		// get database type from migrator
		// useful for debugging...
		if columnTypes, err := cd.reg.GetDB().Migrator().ColumnTypes(model); err == nil {
			for _, ct := range columnTypes {
				if ct.Name() == field.DBName {
					columnInfo.DatabaseType = ct.DatabaseTypeName()
					if nullable, ok := ct.Nullable(); ok {
						columnInfo.Nullable = nullable
					}
					break
				}
			}
		}

		columns[field.DBName] = columnInfo
	}

	cd.cache.Store(modelType, columns)

	return nil
}

type RelationType string

const (
	HasOne    RelationType = "has_one"
	HasMany   RelationType = "has_many"
	BelongsTo RelationType = "belongs_to"
	Many2Many RelationType = "many2many"
)

type RelationshipInfo struct {
	Type           RelationType // hasOne, HasMany, BelongsTo, ManyToMany
	TargetModel    reflect.Type
	TargetTable    string // target table name
	ForeignKey     string // foreign key column
	References     string // referenced column
	JoinTable      string // join table for many2many
	JoinForeignKey string // join table foreign key column
	JoinReferences string // join table referenced column
}

type RelationshipDiscovery struct {
	reg    *Registry
	cache  sync.Map       // reflect.Type -> map[string]*RelationshipInfo (model_type -> field_name -> RelationshipInfo)
	models []reflect.Type // discoverable models
}

func NewRelationshipDiscovery(reg *Registry, models []any) (*RelationshipDiscovery, error) {
	discovableModels := make([]reflect.Type, len(models))
	for i, model := range models {
		discovableModels[i] = reg.GetModelType(model)
	}

	rd := &RelationshipDiscovery{
		reg:    reg,
		cache:  sync.Map{},
		models: discovableModels,
	}

	for _, model := range models {
		if err := rd.discoverRelationships(model); err != nil {
			return nil, fmt.Errorf("failed to instrospec relations for model %v: %w", reg.GetModelType(model).Name(), err)
		}
	}

	return rd, nil
}

func (rd *RelationshipDiscovery) GetRelationships(model any) (map[string]*RelationshipInfo, bool) {
	modelType := rd.reg.GetModelType(model)
	if rel, ok := rd.cache.Load(modelType); ok {
		return rel.(map[string]*RelationshipInfo), true
	}
	return nil, false
}

func (rd *RelationshipDiscovery) GetRelationship(model any, fieldName string) (*RelationshipInfo, bool) {
	if rels, exists := rd.GetRelationships(model); exists {
		rel, found := rels[fieldName]
		return rel, found
	}
	return nil, false
}

func (rd *RelationshipDiscovery) discoverRelationships(model any) error {
	modelType := rd.reg.GetModelType(model)
	if _, exists := rd.cache.Load(modelType); exists {
		return nil
	}

	relationships := make(map[string]*RelationshipInfo)

	stmt := &gorm.Statement{DB: rd.reg.GetDB()}
	err := stmt.Parse(model)
	if err != nil {
		return fmt.Errorf("failed to parse model %s: %w", modelType.Name(), err)
	}

	// discover relationships from struct fields
	err = rd.discoverFromStruct(modelType, stmt.Schema, relationships)
	if err != nil {
		return err
	}

	rd.cache.Store(modelType, relationships)

	return nil
}

func (rd *RelationshipDiscovery) discoverFromStruct(modelType reflect.Type, sch *schema.Schema, relationships map[string]*RelationshipInfo) error {
	for i := 0; i < modelType.NumField(); i++ {
		field := modelType.Field(i)

		// skip non-exported fields
		if !field.IsExported() {
			continue
		}

		// check if this field represents a relationship
		relationshipInfo := rd.analyzeField(modelType, field, sch)
		if relationshipInfo != nil {
			fieldName := rd.reg.GetColumnName(field.Name)
			relationships[fieldName] = relationshipInfo
		}
	}

	return nil
}

func (rd *RelationshipDiscovery) analyzeField(modelType reflect.Type, field reflect.StructField, sch *schema.Schema) *RelationshipInfo {
	fieldType := field.Type

	if !rd.shouldAnalyzeField(fieldType) {
		return nil
	}

	// handle slices (potential has_many or many2many)
	if fieldType.Kind() == reflect.Slice {
		return rd.analyzeSliceField(modelType, field, sch)
	}

	// handle struct pointers (potential belongs_to or has_one)
	if fieldType.Kind() == reflect.Ptr && fieldType.Elem().Kind() == reflect.Struct {
		return rd.analyzePointerField(modelType, field, sch)
	}

	// handle direct structs (embedded or belongs_to)
	if fieldType.Kind() == reflect.Struct {
		return rd.analyzeStructField(modelType, field, sch)
	}

	return nil
}

func (rd *RelationshipDiscovery) shouldAnalyzeField(fieldType reflect.Type) bool {
	fieldType = rd.reg.GetModelType(fieldType)
	return slices.Contains(rd.models, fieldType)
}

// analyzeSliceField analyzes slice fields ([]Model) for has_many or many2many
func (rd *RelationshipDiscovery) analyzeSliceField(modelType reflect.Type, field reflect.StructField, sch *schema.Schema) *RelationshipInfo {
	elemType := field.Type.Elem()

	// handle []Model (direct model slice)
	if elemType.Kind() == reflect.Struct {
		return rd.createRelationshipInfo(modelType, field, elemType, sch)
	}

	// handle []*Model (pointer slice)
	if elemType.Kind() == reflect.Ptr && elemType.Elem().Kind() == reflect.Struct {
		return rd.createRelationshipInfo(modelType, field, elemType.Elem(), sch)
	}

	return nil
}

// analyzePointerField analyzes pointer fields (*Model) for belongs_to or has_one
func (rd *RelationshipDiscovery) analyzePointerField(modelType reflect.Type, field reflect.StructField, sch *schema.Schema) *RelationshipInfo {
	elemType := field.Type.Elem()
	return rd.createRelationshipInfo(modelType, field, elemType, sch)
}

// analyzeStructField analyzes direct struct fields for embedded or belongs_to
func (rd *RelationshipDiscovery) analyzeStructField(modelType reflect.Type, field reflect.StructField, sch *schema.Schema) *RelationshipInfo {
	// check if it's an embedded struct
	if field.Anonymous {
		// this is an embedded struct, not a relationship
		return nil
	}

	return rd.createRelationshipInfo(modelType, field, field.Type, sch)
}

// createRelationshipInfo creates RelationshipInfo based on field analysis
func (rd *RelationshipDiscovery) createRelationshipInfo(modelType reflect.Type, field reflect.StructField, targetType reflect.Type, sch *schema.Schema) *RelationshipInfo {
	info := &RelationshipInfo{
		TargetModel: targetType,
		TargetTable: rd.reg.GetTableName(targetType),
	}

	// parse GORM tags to determine relationship type and properties
	rd.parseGORMTags(info, field)

	// if no explicit relationship type found, infer from field structure
	if info.Type == "" {
		rd.inferRelationshipType(info, field, sch)
	}

	// infer foreignkey
	if info.ForeignKey == "" {
		switch info.Type {
		// case BelongsTo: (already handled in inferRelationshipType)
		case HasOne, HasMany:
			info.ForeignKey = rd.reg.GetColumnName(modelType.Name() + "ID")
		case Many2Many:
			info.ForeignKey = "id"
		}
	}

	// set default references if not specified
	if info.References == "" {
		info.References = "id"
	}

	// handle many to many join columns
	if info.Type == Many2Many && info.JoinForeignKey == "" {
		info.JoinForeignKey = rd.reg.GetColumnName(modelType.Name() + "ID")
	}

	if info.Type == Many2Many && info.JoinReferences == "" {
		info.JoinReferences = rd.reg.GetColumnName(targetType.Name() + "ID")
	}

	return info
}

// parseGORMTags parses GORM struct tags for relationship information
func (rd *RelationshipDiscovery) parseGORMTags(info *RelationshipInfo, field reflect.StructField) {
	gormTag := field.Tag.Get("gorm")
	tags := rd.parseTagString(gormTag)

	if joinTable, exists := tags["many2many"]; exists {
		info.Type = Many2Many
		info.JoinTable = joinTable
	}

	if fk, exists := tags["foreignkey"]; exists {
		info.ForeignKey = rd.reg.GetColumnName(fk)
	}

	if ref, exists := tags["references"]; exists {
		info.References = rd.reg.GetColumnName(ref)
	}

	if fk, exists := tags["joinforeignkey"]; exists {
		info.JoinForeignKey = rd.reg.GetColumnName(fk)
	}

	if ref, exists := tags["joinreferences"]; exists {
		info.JoinReferences = rd.reg.GetColumnName(ref)
	}
}

// inferRelationshipType infers the relationship type based on field structure
func (rd *RelationshipDiscovery) inferRelationshipType(info *RelationshipInfo, field reflect.StructField, sch *schema.Schema) {
	fieldType := field.Type

	// if it's a slice, it's either has_many or many2many (already handled many2many in tags)
	if fieldType.Kind() == reflect.Slice {
		if info.Type == "" {
			info.Type = HasMany
		}
		return
	}

	// if it's a pointer or direct struct, it's either belongs_to or has_one
	// default to belongs_to for single relationships
	if fieldType.Kind() == reflect.Ptr || fieldType.Kind() == reflect.Struct {
		// check if there's a foreign key field in the current model that matches this relationship
		foreignKeyName := info.ForeignKey
		if foreignKeyName == "" {
			foreignKeyName = field.Name + "ID"
		}
		if rd.hasField(sch, foreignKeyName) {
			info.Type = BelongsTo
			if info.ForeignKey == "" {
				info.ForeignKey = rd.reg.GetColumnName(foreignKeyName)
			}
		} else {
			info.Type = HasOne
		}
	}
}

// parseTagString parses a GORM tag string into a map
func (rd *RelationshipDiscovery) parseTagString(tag string) map[string]string {
	result := make(map[string]string)

	if tag == "" {
		return result
	}

	parts := strings.SplitSeq(tag, ";")
	for part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		if strings.Contains(part, ":") {
			kv := strings.SplitN(part, ":", 2)
			result[strings.ToLower(strings.TrimSpace(kv[0]))] = strings.TrimSpace(kv[1])
		} else {
			result[strings.ToLower(part)] = ""
		}
	}

	return result
}

// hasField checks if a schema has a particular field
func (rd *RelationshipDiscovery) hasField(sch *schema.Schema, fieldName string) bool {
	for _, field := range sch.Fields {
		if strings.EqualFold(field.DBName, fieldName) || strings.EqualFold(field.Name, fieldName) {
			return true
		}
	}
	return false
}

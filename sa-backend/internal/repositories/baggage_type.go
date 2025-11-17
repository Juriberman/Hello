package repositories

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type BaggageTypeRepository struct {
	db           *gorm.DB
	queryFactory *dynamicquery.QueryFactory
}

func NewBaggageTypeRepository(db *gorm.DB, queryFactory *dynamicquery.QueryFactory) *BaggageTypeRepository {
	return &BaggageTypeRepository{db: db, queryFactory: queryFactory}
}

func (r *BaggageTypeRepository) WithTx(tx *gorm.DB) *BaggageTypeRepository {
	if tx == nil {
		return r
	}
	return &BaggageTypeRepository{
		db:           tx,
		queryFactory: r.queryFactory.WithTx(tx),
	}
}

func (r *BaggageTypeRepository) Create(m *models.BaggageType) (*models.BaggageType, error) {
	if err := r.db.Create(m).Error; err != nil {
		return nil, fmt.Errorf("failed to create baggage_type: %w", err)
	}
	return m, nil
}

func (r *BaggageTypeRepository) GetByID(id uint) (*models.BaggageType, error) {
	var m models.BaggageType
	if err := r.db.First(&m, id).Error; err != nil {
		return nil, fmt.Errorf("failed to get baggage_type by id %d: %w", id, err)
	}
	return &m, nil
}

// หาโดยรหัส baggage_type_id (สตริง)
func (r *BaggageTypeRepository) GetByBaggageTypeId(btId string) (*models.BaggageType, error) {
	var m models.BaggageType
	if err := r.db.Where("baggage_type_id = ?", btId).First(&m).Error; err != nil {
		return nil, fmt.Errorf("failed to get baggage_type by baggage_type_id %s: %w", btId, err)
	}
	return &m, nil
}

func (r *BaggageTypeRepository) GetAll(option *dynamicquery.QueryOption) ([]*models.BaggageType, int, error) {
	if option == nil {
		option = &dynamicquery.QueryOption{}
	}

	var rows []*models.BaggageType
	var total int64

	builder := r.queryFactory.ForModel(models.BaggageType{}).WithFilter(option.Filter)

	countQ, err := builder.Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count baggage_types: %w", err)
	}
	if err := countQ.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count baggage_types: %w", err)
	}

	dataQ, err := builder.WithOrdering(option.Order).WithPagination(option.Pagination).Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get baggage_types: %w", err)
	}
	if err := dataQ.Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get baggage_types: %w", err)
	}
	return rows, int(total), nil
}

func (r *BaggageTypeRepository) Update(id uint, values map[string]any) (*models.BaggageType, error) {
	var m models.BaggageType
	res := r.db.Model(&m).Clauses(clause.Returning{}).Where("id = ?", id).Updates(values)
	if res.Error != nil {
		return nil, fmt.Errorf("failed to update baggage_type %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, fmt.Errorf("failed to update baggage_type %d: %w", id, gorm.ErrRecordNotFound)
	}
	// reload (ยังคงไม่ Preload)
	if err := r.db.First(&m, id).Error; err != nil {
		return nil, fmt.Errorf("failed to reload baggage_type %d: %w", id, err)
	}
	return &m, nil
}

func (r *BaggageTypeRepository) DeleteByID(id uint) error {
	return r.DeleteByIDs([]uint{id})
}

func (r *BaggageTypeRepository) DeleteByIDs(ids []uint) error {
	res := r.db.Delete(&models.BaggageType{}, ids)
	if res.Error != nil {
		return fmt.Errorf("failed to delete baggage_types %v: %w", ids, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("failed to delete baggage_types %v: %w", ids, gorm.ErrRecordNotFound)
	}
	return nil
}

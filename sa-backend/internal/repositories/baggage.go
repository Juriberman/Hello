package repositories

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type BaggageRepository struct {
	db           *gorm.DB
	queryFactory *dynamicquery.QueryFactory
}

func NewBaggageRepository(db *gorm.DB, queryFactory *dynamicquery.QueryFactory) *BaggageRepository {
	return &BaggageRepository{db: db, queryFactory: queryFactory}
}

func (r *BaggageRepository) WithTx(tx *gorm.DB) *BaggageRepository {
	if tx == nil {
		return r
	}
	return &BaggageRepository{
		db:           tx,
		queryFactory: r.queryFactory,
	}
}

func (r *BaggageRepository) Create(b *models.Baggage) (*models.Baggage, error) {
	if err := r.db.Create(b).Error; err != nil {
		return nil, fmt.Errorf("failed to create baggage: %w", err)
	}
	return b, nil
}

func (r *BaggageRepository) GetByID(id uint) (*models.Baggage, error) {
	var m models.Baggage
	if err := r.db.First(&m, id).Error; err != nil {
		return nil, fmt.Errorf("failed to get baggage by id %d: %w", id, err)
	}
	return &m, nil
}

func (r *BaggageRepository) GetByTag(tag string) (*models.Baggage, error) {
	var m models.Baggage
	if err := r.db.Where("tag = ?", tag).First(&m).Error; err != nil {
		return nil, fmt.Errorf("failed to get baggage by tag %s: %w", tag, err)
	}
	return &m, nil
}

func (r *BaggageRepository) GetAll(option *dynamicquery.QueryOption) ([]*models.Baggage, int, error) {
	if option == nil {
		option = &dynamicquery.QueryOption{}
	}
	var rows []*models.Baggage
	var total int64

	builder := r.queryFactory.ForModel(models.Baggage{}).
		WithFilter(option.Filter)

	countQ, err := builder.Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count baggage: %w", err)
	}
	if err := countQ.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count baggage: %w", err)
	}

	dataQ, err := builder.
		WithOrdering(option.Order).
		WithPagination(option.Pagination).
		Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get baggage: %w", err)
	}
	if err := dataQ.Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get baggage: %w", err)
	}
	return rows, int(total), nil
}

func (r *BaggageRepository) Update(id uint, values map[string]any) (*models.Baggage, error) {
	var m models.Baggage
	res := r.db.Model(&m).Clauses(clause.Returning{}).Where("id = ?", id).Updates(values)
	if res.Error != nil {
		return nil, fmt.Errorf("failed to update baggage %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, fmt.Errorf("failed to update baggage %d: %w", id, gorm.ErrRecordNotFound)
	}
	return &m, nil
}

func (r *BaggageRepository) DeleteByID(id uint) error {
	return r.DeleteByIDs([]uint{id})
}

func (r *BaggageRepository) DeleteByIDs(ids []uint) error {
	res := r.db.Delete(&models.Baggage{}, ids)
	if res.Error != nil {
		return fmt.Errorf("failed to delete baggage %v: %w", ids, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("failed to delete baggage %v: %w", ids, gorm.ErrRecordNotFound)
	}
	return nil
}

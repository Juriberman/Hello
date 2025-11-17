package repositories

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type BaggageStatusRepository struct {
	db           *gorm.DB
	queryFactory *dynamicquery.QueryFactory
}

func NewBaggageStatusRepository(db *gorm.DB, queryFactory *dynamicquery.QueryFactory) *BaggageStatusRepository {
	return &BaggageStatusRepository{db: db, queryFactory: queryFactory}
}

func (r *BaggageStatusRepository) WithTx(tx *gorm.DB) *BaggageStatusRepository {
	if tx == nil {
		return r
	}
	return &BaggageStatusRepository{
		db:           tx,
		queryFactory: r.queryFactory.WithTx(tx),
	}
}

func (r *BaggageStatusRepository) Create(m *models.BaggageStatus) (*models.BaggageStatus, error) {
	if err := r.db.Create(m).Error; err != nil {
		return nil, fmt.Errorf("failed to create baggage_status: %w", err)
	}
	return m, nil
}

func (r *BaggageStatusRepository) GetByID(id uint) (*models.BaggageStatus, error) {
	var m models.BaggageStatus
	if err := r.db.First(&m, id).Error; err != nil {
		return nil, fmt.Errorf("failed to get baggage_status by id %d: %w", id, err)
	}
	return &m, nil
}

// หาโดยรหัส baggage_status_id (สตริง)
func (r *BaggageStatusRepository) GetByBaggageStatusId(bsId string) (*models.BaggageStatus, error) {
	var m models.BaggageStatus
	if err := r.db.Where("baggage_status_id = ?", bsId).First(&m).Error; err != nil {
		return nil, fmt.Errorf("failed to get baggage_status by baggage_status_id %s: %w", bsId, err)
	}
	return &m, nil
}

func (r *BaggageStatusRepository) GetAll(option *dynamicquery.QueryOption) ([]*models.BaggageStatus, int, error) {
	if option == nil {
		option = &dynamicquery.QueryOption{}
	}

	var rows []*models.BaggageStatus
	var total int64

	builder := r.queryFactory.ForModel(models.BaggageStatus{}).WithFilter(option.Filter)

	countQ, err := builder.Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count baggage_statuses: %w", err)
	}
	if err := countQ.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count baggage_statuses: %w", err)
	}

	dataQ, err := builder.WithOrdering(option.Order).WithPagination(option.Pagination).Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get baggage_statuses: %w", err)
	}
	if err := dataQ.Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get baggage_statuses: %w", err)
	}
	return rows, int(total), nil
}

func (r *BaggageStatusRepository) Update(id uint, values map[string]any) (*models.BaggageStatus, error) {
	var m models.BaggageStatus
	res := r.db.Model(&m).Clauses(clause.Returning{}).Where("id = ?", id).Updates(values)
	if res.Error != nil {
		return nil, fmt.Errorf("failed to update baggage_status %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, fmt.Errorf("failed to update baggage_status %d: %w", id, gorm.ErrRecordNotFound)
	}
	// reload (ไม่ Preload)
	if err := r.db.First(&m, id).Error; err != nil {
		return nil, fmt.Errorf("failed to reload baggage_status %d: %w", id, err)
	}
	return &m, nil
}

func (r *BaggageStatusRepository) DeleteByID(id uint) error {
	return r.DeleteByIDs([]uint{id})
}

func (r *BaggageStatusRepository) DeleteByIDs(ids []uint) error {
	res := r.db.Delete(&models.BaggageStatus{}, ids)
	if res.Error != nil {
		return fmt.Errorf("failed to delete baggage_statuses %v: %w", ids, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("failed to delete baggage_statuses %v: %w", ids, gorm.ErrRecordNotFound)
	}
	return nil
}

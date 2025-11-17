package repositories

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type StaffStatusRepository struct {
	db           *gorm.DB
	queryFactory *dynamicquery.QueryFactory
}

func NewStaffStatusRepository(db *gorm.DB, queryFactory *dynamicquery.QueryFactory) *StaffStatusRepository {
	return &StaffStatusRepository{db: db, queryFactory: queryFactory}
}

func (r *StaffStatusRepository) WithTx(tx *gorm.DB) *StaffStatusRepository {
	if tx == nil {
		return r
	}
	return &StaffStatusRepository{
		db:           tx,
		queryFactory: r.queryFactory.WithTx(tx),
	}
}

func (r *StaffStatusRepository) Create(m *models.StaffStatus) (*models.StaffStatus, error) {
	if err := r.db.Create(m).Error; err != nil {
		return nil, fmt.Errorf("failed to create staff_status: %w", err)
	}
	return m, nil
}

func (r *StaffStatusRepository) GetByID(id uint) (*models.StaffStatus, error) {
	var m models.StaffStatus
	if err := r.db.First(&m, id).Error; err != nil {
		return nil, fmt.Errorf("failed to get staff_status by id %d: %w", id, err)
	}
	return &m, nil
}

func (r *StaffStatusRepository) GetAll(option *dynamicquery.QueryOption) ([]*models.StaffStatus, int, error) {
	if option == nil {
		option = &dynamicquery.QueryOption{}
	}

	var rows []*models.StaffStatus
	var total int64

	builder := r.queryFactory.ForModel(models.StaffStatus{}).
		WithFilter(option.Filter)

	countQ, err := builder.Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count staff_statuses: %w", err)
	}
	if err := countQ.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count staff_statuses: %w", err)
	}

	dataQ, err := builder.
		WithOrdering(option.Order).
		WithPagination(option.Pagination).
		Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get staff_statuses: %w", err)
	}
	if err := dataQ.Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get staff_statuses: %w", err)
	}
	return rows, int(total), nil
}

func (r *StaffStatusRepository) Update(id uint, values map[string]any) (*models.StaffStatus, error) {
	var m models.StaffStatus
	res := r.db.Model(&m).Clauses(clause.Returning{}).Where("id = ?", id).Updates(values)
	if res.Error != nil {
		return nil, fmt.Errorf("failed to update staff_status %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, fmt.Errorf("failed to update staff_status %d: %w", id, gorm.ErrRecordNotFound)
	}
	return &m, nil
}

func (r *StaffStatusRepository) DeleteByID(id uint) error {
	return r.DeleteByIDs([]uint{id})
}

func (r *StaffStatusRepository) DeleteByIDs(ids []uint) error {
	res := r.db.Delete(&models.StaffStatus{}, ids)
	if res.Error != nil {
		return fmt.Errorf("failed to delete staff_statuses %v: %w", ids, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("failed to delete staff_statuses %v: %w", ids, gorm.ErrRecordNotFound)
	}
	return nil
}

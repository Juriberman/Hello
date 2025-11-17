package repositories

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type StaffRepository struct {
	db           *gorm.DB
	queryFactory *dynamicquery.QueryFactory
}

func NewStaffRepository(db *gorm.DB, queryFactory *dynamicquery.QueryFactory) *StaffRepository {
	return &StaffRepository{db: db, queryFactory: queryFactory}
}

func (r *StaffRepository) WithTx(tx *gorm.DB) *StaffRepository {
	if tx == nil {
		return r
	}
	return &StaffRepository{
		db:           tx,
		queryFactory: r.queryFactory.WithTx(tx),
	}
}

func (r *StaffRepository) Create(staff *models.Staff) (*models.Staff, error) {
	if err := r.db.Create(staff).Error; err != nil {
		return nil, fmt.Errorf("failed to create staff: %w", err)
	}
	return staff, nil
}

func (r *StaffRepository) GetByID(id uint) (*models.Staff, error) {
	var m models.Staff
	if err := r.db.
		Preload("Status").
		First(&m, id).Error; err != nil {
		return nil, fmt.Errorf("failed to get staff by id %d: %w", id, err)
	}
	return &m, nil
}

func (r *StaffRepository) GetByCode(code string) (*models.Staff, error) {
	var m models.Staff

	if err := r.db.
		Preload("Status").
		Where("code = ?", code).
		First(&m).Error; err != nil {
		return nil, fmt.Errorf("failed to get staff by code %s: %w", code, err)
	}
	return &m, nil
}

func (r *StaffRepository) GetAll(option *dynamicquery.QueryOption) ([]*models.Staff, int, error) {
	if option == nil {
		option = &dynamicquery.QueryOption{}
	}

	var rows []*models.Staff
	var total int64

	builder := r.queryFactory.ForModel(models.Staff{}).
		WithFilter(option.Filter)

	countQ, err := builder.Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count staffs: %w", err)
	}
	if err := countQ.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count staffs: %w", err)
	}

	dataQ, err := builder.
		WithOrdering(option.Order).
		WithPagination(option.Pagination).
		Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get staffs: %w", err)
	}

	// preload ความสัมพันธ์ 1:1 เพื่อดึงสถานะล่าสุด
	dataQ = dataQ.Preload("Status")

	if err := dataQ.Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get staffs: %w", err)
	}

	return rows, int(total), nil
}

func (r *StaffRepository) Update(id uint, values map[string]any) (*models.Staff, error) {
	var m models.Staff
	res := r.db.Model(&m).Clauses(clause.Returning{}).Where("id = ?", id).Updates(values)
	if res.Error != nil {
		return nil, fmt.Errorf("failed to update staff %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, fmt.Errorf("failed to update staff %d: %w", id, gorm.ErrRecordNotFound)
	}

	return &m, nil
}

func (r *StaffRepository) DeleteByID(id uint) error {
	return r.DeleteByIDs([]uint{id})
}

func (r *StaffRepository) DeleteByIDs(ids []uint) error {
	res := r.db.Delete(&models.Staff{}, ids)
	if res.Error != nil {
		return fmt.Errorf("failed to delete staffs %v: %w", ids, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("failed to delete staffs %v: %w", ids, gorm.ErrRecordNotFound)
	}
	return nil
}

package repositories

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
)

type PassengerStatusRepository struct {
	db           *gorm.DB
	queryFactory *dynamicquery.QueryFactory
}

func NewPassengerStatusRepository(db *gorm.DB, qf *dynamicquery.QueryFactory) *PassengerStatusRepository {
	return &PassengerStatusRepository{db: db, queryFactory: qf}
}

func (r *PassengerStatusRepository) WithTx(tx *gorm.DB) *PassengerStatusRepository {
	if tx == nil {
		return r
	}
	return &PassengerStatusRepository{
		db:           tx,
		queryFactory: r.queryFactory.WithTx(tx),
	}
}

func (r *PassengerStatusRepository) Create(vs *models.PassengerStatus) (*models.PassengerStatus, error) {
	if err := r.db.Create(vs).Error; err != nil {
		return nil, fmt.Errorf("failed to create passenger_status: %w", err)
	}
	return vs, nil
}

func (r *PassengerStatusRepository) GetAll(option *dynamicquery.QueryOption) ([]*models.PassengerStatus, int, error) {
	if option == nil {
		option = &dynamicquery.QueryOption{}
	}

	var items []*models.PassengerStatus
	var total int64

	builder := r.queryFactory.ForModel(models.PassengerStatus{}).WithFilter(option.Filter)

	countQuery, err := builder.Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build count query: %w", err)
	}
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count passenger_statuses: %w", err)
	}

	dataQuery, err := builder.WithOrdering(option.Order).WithPagination(option.Pagination).Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build data query: %w", err)
	}
	if err := dataQuery.Find(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get passenger_statuses: %w", err)
	}

	return items, int(total), nil
}

func (r *PassengerStatusRepository) GetByID(id uint) (*models.PassengerStatus, error) {
	var item models.PassengerStatus
	if err := r.db.First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *PassengerStatusRepository) Update(vs *models.PassengerStatus) (*models.PassengerStatus, error) {
	if err := r.db.Save(vs).Error; err != nil {
		return nil, fmt.Errorf("failed to update passenger_status: %w", err)
	}
	return vs, nil
}

func (r *PassengerStatusRepository) DeleteByID(id uint) error {
	if err := r.db.Delete(&models.PassengerStatus{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete passenger_status: %w", err)
	}
	return nil
}

func (r *PassengerStatusRepository) DeleteByIDs(ids []uint) (int64, error) {
	tx := r.db.Delete(&models.PassengerStatus{}, ids)
	if tx.Error != nil {
		return 0, fmt.Errorf("failed to delete passenger_statuses: %w", tx.Error)
	}
	return tx.RowsAffected, nil
}

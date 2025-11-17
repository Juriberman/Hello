package repositories

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
)

type VehicleStatusRepository struct {
	db           *gorm.DB
	queryFactory *dynamicquery.QueryFactory
}

func NewVehicleStatusRepository(db *gorm.DB, qf *dynamicquery.QueryFactory) *VehicleStatusRepository {
	return &VehicleStatusRepository{db: db, queryFactory: qf}
}

func (r *VehicleStatusRepository) WithTx(tx *gorm.DB) *VehicleStatusRepository {
	if tx == nil {
		return r
	}
	return &VehicleStatusRepository{
		db:           tx,
		queryFactory: r.queryFactory.WithTx(tx),
	}
}

func (r *VehicleStatusRepository) Create(vs *models.VehicleStatus) (*models.VehicleStatus, error) {
	if err := r.db.Create(vs).Error; err != nil {
		return nil, fmt.Errorf("failed to create vehicle_status: %w", err)
	}
	return vs, nil
}

func (r *VehicleStatusRepository) GetAll(option *dynamicquery.QueryOption) ([]*models.VehicleStatus, int, error) {
	if option == nil {
		option = &dynamicquery.QueryOption{}
	}

	var items []*models.VehicleStatus
	var total int64

	builder := r.queryFactory.ForModel(models.VehicleStatus{}).WithFilter(option.Filter)

	countQuery, err := builder.Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build count query: %w", err)
	}
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count vehicle_statuses: %w", err)
	}

	dataQuery, err := builder.WithOrdering(option.Order).WithPagination(option.Pagination).Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build data query: %w", err)
	}
	if err := dataQuery.Find(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get vehicle_statuses: %w", err)
	}

	return items, int(total), nil
}

func (r *VehicleStatusRepository) GetByID(id uint) (*models.VehicleStatus, error) {
	var item models.VehicleStatus
	if err := r.db.First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *VehicleStatusRepository) Update(vs *models.VehicleStatus) (*models.VehicleStatus, error) {
	if err := r.db.Save(vs).Error; err != nil {
		return nil, fmt.Errorf("failed to update vehicle_status: %w", err)
	}
	return vs, nil
}

func (r *VehicleStatusRepository) DeleteByID(id uint) error {
	if err := r.db.Delete(&models.VehicleStatus{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete vehicle_status: %w", err)
	}
	return nil
}

func (r *VehicleStatusRepository) DeleteByIDs(ids []uint) (int64, error) {
	tx := r.db.Delete(&models.VehicleStatus{}, ids)
	if tx.Error != nil {
		return 0, fmt.Errorf("failed to delete vehicle_statuses: %w", tx.Error)
	}
	return tx.RowsAffected, nil
}

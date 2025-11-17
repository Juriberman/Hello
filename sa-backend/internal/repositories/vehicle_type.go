package repositories

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
)

type VehicleTypeRepository struct {
	db           *gorm.DB
	queryFactory *dynamicquery.QueryFactory
}

func NewVehicleTypeRepository(db *gorm.DB, queryFactory *dynamicquery.QueryFactory) *VehicleTypeRepository {
	return &VehicleTypeRepository{
		db:           db,
		queryFactory: queryFactory,
	}
}

func (r *VehicleTypeRepository) WithTx(tx *gorm.DB) *VehicleTypeRepository {
	if tx == nil {
		return r
	}
	return &VehicleTypeRepository{
		db:           tx,
		queryFactory: r.queryFactory.WithTx(tx),
	}
}

func (r *VehicleTypeRepository) Create(vehicleType *models.VehicleType) (*models.VehicleType, error) {
	if err := r.db.Create(vehicleType).Error; err != nil {
		return nil, fmt.Errorf("failed to create vehicle_types: %w", err)
	}
	return vehicleType, nil
}

func (r *VehicleTypeRepository) GetAll(option *dynamicquery.QueryOption) ([]*models.VehicleType, int, error) {
	if option == nil {
		option = &dynamicquery.QueryOption{}
	}

	var vehicleTypes []*models.VehicleType
	var total int64

	builder := r.queryFactory.ForModel(models.VehicleType{}).
		WithFilter(option.Filter)

	countQuery, err := builder.Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count vehicle_types: %w", err)
	}
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count vehicle_types: %w", err)
	}

	dataQuery, err := builder.
		WithOrdering(option.Order).
		WithPagination(option.Pagination).
		Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get vehicle_types: %w", err)
	}
	if err := dataQuery.Find(&vehicleTypes).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get vehicle_types: %w", err)
	}

	return vehicleTypes, int(total), nil
}

func (r *VehicleTypeRepository) GetByID(id uint) (*models.VehicleType, error) {
	var vt models.VehicleType
	if err := r.db.First(&vt, id).Error; err != nil {
		return nil, err
	}
	return &vt, nil
}

func (r *VehicleTypeRepository) Update(vt *models.VehicleType) (*models.VehicleType, error) {
	if err := r.db.Save(vt).Error; err != nil {
		return nil, fmt.Errorf("failed to update vehicle_type: %w", err)
	}
	return vt, nil
}

func (r *VehicleTypeRepository) DeleteByID(id uint) error {
	if err := r.db.Delete(&models.VehicleType{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete vehicle_type: %w", err)
	}
	return nil
}

func (r *VehicleTypeRepository) DeleteByIDs(ids []uint) (int64, error) {
	tx := r.db.Delete(&models.VehicleType{}, ids)
	if tx.Error != nil {
		return 0, fmt.Errorf("failed to delete vehicle_types: %w", tx.Error)
	}
	return tx.RowsAffected, nil
}

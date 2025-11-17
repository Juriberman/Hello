package repositories

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
)

type SeatRepository struct {
	db           *gorm.DB
	queryFactory *dynamicquery.QueryFactory
}

func NewSeatRepository(db *gorm.DB, qf *dynamicquery.QueryFactory) *SeatRepository {
	return &SeatRepository{db: db, queryFactory: qf}
}

func (r *SeatRepository) WithTx(tx *gorm.DB) *SeatRepository {
	if tx == nil {
		return r
	}
	return &SeatRepository{
		db:           tx,
		queryFactory: r.queryFactory.WithTx(tx),
	}
}

func (r *SeatRepository) preload(q *gorm.DB) *gorm.DB {
	return q.
		Preload("Vehicle").
		Preload("Vehicle.VehicleType").
		Preload("Vehicle.VehicleStatus")
}

func (r *SeatRepository) Create(s *models.Seat) (*models.Seat, error) {
	if err := r.db.Create(s).Error; err != nil {
		return nil, fmt.Errorf("failed to create seat: %w", err)
	}
	return s, nil
}

func (r *SeatRepository) GetAll(option *dynamicquery.QueryOption) ([]*models.Seat, int, error) {
	if option == nil {
		option = &dynamicquery.QueryOption{}
	}
	var items []*models.Seat
	var total int64

	builder := r.queryFactory.ForModel(models.Seat{}).WithFilter(option.Filter)

	countQuery, err := builder.Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build count query: %w", err)
	}
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count seats: %w", err)
	}

	dataQuery, err := builder.WithOrdering(option.Order).WithPagination(option.Pagination).Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build data query: %w", err)
	}

	dataQuery = r.preload(dataQuery)
	if err := dataQuery.Find(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get seats: %w", err)
	}
	return items, int(total), nil
}

func (r *SeatRepository) GetByID(id uint) (*models.Seat, error) {
	var s models.Seat
	if err := r.db.First(&s, id).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *SeatRepository) Update(s *models.Seat) (*models.Seat, error) {
	if err := r.db.Save(s).Error; err != nil {
		return nil, fmt.Errorf("failed to update seat: %w", err)
	}
	return s, nil
}

func (r *SeatRepository) DeleteByID(id uint) error {
	if err := r.db.Delete(&models.Seat{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete seat: %w", err)
	}
	return nil
}

func (r *SeatRepository) DeleteByIDs(ids []uint) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	tx := r.db.Delete(&models.Seat{}, ids)
	if tx.Error != nil {
		return 0, fmt.Errorf("failed to delete seats: %w", tx.Error)
	}
	return tx.RowsAffected, nil
}

func (r *SeatRepository) GetAllByVehicleID(vehicleID uint, option *dynamicquery.QueryOption) ([]*models.Seat, int, error) {
	if option == nil {
		option = &dynamicquery.QueryOption{}
	}
	var items []*models.Seat
	var total int64

	builder := r.queryFactory.ForModel(models.Seat{}).WithFilter(option.Filter)

	countQuery, err := builder.Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build count query: %w", err)
	}
	if err := countQuery.Where("vehicle_id = ?", vehicleID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count seats: %w", err)
	}

	dataQuery, err := builder.WithOrdering(option.Order).WithPagination(option.Pagination).Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build data query: %w", err)
	}
	if err := dataQuery.Where("vehicle_id = ?", vehicleID).Find(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get seats: %w", err)
	}
	return items, int(total), nil
}

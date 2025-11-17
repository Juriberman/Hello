package repositories

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
)

type VehicleRepository struct {
	db           *gorm.DB
	queryFactory *dynamicquery.QueryFactory
}

func NewVehicleRepository(db *gorm.DB, qf *dynamicquery.QueryFactory) *VehicleRepository {
	return &VehicleRepository{db: db, queryFactory: qf}
}

func (r *VehicleRepository) WithTx(tx *gorm.DB) *VehicleRepository {
	if tx == nil {
		return r
	}
	return &VehicleRepository{
		db:           tx,
		queryFactory: r.queryFactory.WithTx(tx),
	}
}

func (r *VehicleRepository) preload(q *gorm.DB) *gorm.DB {
	return q.
		Preload("VehicleType").
		Preload("VehicleStatus").
		Preload("Seats").
		Preload("CurrentStation")
}

func (r *VehicleRepository) Create(v *models.Vehicle) (*models.Vehicle, error) {
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(v).Error; err != nil {
			return fmt.Errorf("failed to create vehicle: %w", err)
		}
		seatCodes := []string{
			"A1", "A2", "A3", "A4", "A5", "A6", "A7", "A8",
			"B1", "B2", "B3", "B4", "B5", "B6", "B7", "B8",
			"C1", "C2", "C3", "C4", "C5", "C6", "C7", "C8", "C9", "C10", "C11",
			"D1", "D2", "D3", "D4", "D5", "D6", "D7", "D8", "D9", "D10", "D11",
		}
		var seats []models.Seat
		for _, code := range seatCodes {
			seats = append(seats, models.Seat{
				Name:      code,
				VehicleID: v.ID,
			})
		}
		if err := tx.Create(&seats).Error; err != nil {
			return fmt.Errorf("failed to create seats: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}
	var out models.Vehicle
	if err := r.preload(r.db).First(&out, v.ID).Error; err != nil {
		return nil, fmt.Errorf("created but failed to load relations: %w", err)
	}
	return &out, nil
}

func (r *VehicleRepository) GetAll(option *dynamicquery.QueryOption) ([]*models.Vehicle, int, error) {
	if option == nil {
		option = &dynamicquery.QueryOption{}
	}
	var items []*models.Vehicle
	var total int64

	builder := r.queryFactory.ForModel(models.Vehicle{}).WithFilter(option.Filter)

	countQuery, err := builder.Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build count query: %w", err)
	}
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count vehicles: %w", err)
	}

	dataQuery, err := builder.WithOrdering(option.Order).WithPagination(option.Pagination).Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build data query: %w", err)
	}
	dataQuery = dataQuery.Preload("VehicleType").Preload("VehicleStatus").Preload("CurrentStation")
	if err := dataQuery.Find(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get vehicles: %w", err)
	}
	return items, int(total), nil
}

func (r *VehicleRepository) GetByID(id uint) (*models.Vehicle, error) {
	var item models.Vehicle
	if err := r.db.Preload("VehicleType").Preload("VehicleStatus").Preload("CurrentStation").First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *VehicleRepository) Update(v *models.Vehicle) (*models.Vehicle, error) {

	tx := r.db.Model(&models.Vehicle{}).
		Where("id = ?", v.ID).
		Updates(map[string]any{
			"license_plate": v.LicensePlate,
			"model":         v.Model,
			"type_id":       v.TypeID,
			"status_id":     v.StatusID,
		})

	if tx.Error != nil {
		return nil, fmt.Errorf("failed to update vehicle: %w", tx.Error)
	}

	var out models.Vehicle
	if err := r.preload(r.db).First(&out, v.ID).Error; err != nil {
		return nil, fmt.Errorf("updated but failed to load relations: %w", err)
	}
	return &out, nil
}

func (r *VehicleRepository) DeleteByID(id uint) error {
	if err := r.db.Delete(&models.Vehicle{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete vehicle: %w", err)
	}
	return nil
}

func (r *VehicleRepository) DeleteByIDs(ids []uint) (int64, error) {
	tx := r.db.Delete(&models.Vehicle{}, ids)
	if tx.Error != nil {
		return 0, fmt.Errorf("failed to delete vehicles: %w", tx.Error)
	}
	return tx.RowsAffected, nil
}

func (r *VehicleRepository) UpdateCurrentStation(vehicleID uint, stationID uint) error {
	return r.db.Model(&models.Vehicle{}).
		Where("id = ?", vehicleID).
		Update("current_station_id", stationID).Error
}

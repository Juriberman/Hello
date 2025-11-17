package repositories

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
)

type TripRepository struct {
	db           *gorm.DB
	queryFactory *dynamicquery.QueryFactory
}

func NewTripRepository(db *gorm.DB, qf *dynamicquery.QueryFactory) *TripRepository {
	return &TripRepository{db: db, queryFactory: qf}
}

func (r *TripRepository) WithTx(tx *gorm.DB) *TripRepository {
	if tx == nil {
		return r
	}
	return &TripRepository{
		db:           tx,
		queryFactory: r.queryFactory.WithTx(tx),
	}
}

func (r *TripRepository) preload(q *gorm.DB) *gorm.DB {
	return q.
		Preload("Route").
		Preload("Route.Origin").
		Preload("Route.Destination").
		Preload("Vehicle").
		Preload("Vehicle.VehicleType").
		Preload("Vehicle.VehicleStatus").
		Preload("StaffAssignments").
		Preload("StaffAssignments.Staff").
		Preload("StaffAssignments.Staff.Status")
}

func (r *TripRepository) Create(t *models.Trip) (*models.Trip, error) {
	if err := r.db.Create(t).Error; err != nil {
		return nil, fmt.Errorf("failed to create trip: %w", err)
	}
	var out models.Trip
	if err := r.preload(r.db).First(&out, t.ID).Error; err != nil {
		return nil, fmt.Errorf("created but failed to load relations: %w", err)
	}
	return &out, nil
}

func (r *TripRepository) GetAll(option *dynamicquery.QueryOption) ([]*models.Trip, int, error) {
	if option == nil {
		option = &dynamicquery.QueryOption{}
	}
	var items []*models.Trip
	var total int64

	builder := r.queryFactory.ForModel(models.Trip{}).WithFilter(option.Filter)

	countQuery, err := builder.Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build count query: %w", err)
	}
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count trips: %w", err)
	}

	dataQuery, err := builder.WithPagination(option.Pagination).Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build data query: %w", err)
	}
	if option.Order != nil && len(option.Order.Orders) > 0 {
		for _, ord := range option.Order.Orders {
			field := ord.Column
			dir := ord.Direction.ToSQL()

			switch field {
			case "route":
				// sort ตามชื่อสถานีต้นทาง -> ปลายทาง
				dataQuery = dataQuery.
					Joins("JOIN routes r ON trips.route_id = r.id").
					Joins("JOIN stations o ON r.origin_id = o.id").
					Joins("JOIN stations d ON r.destination_id = d.id").
					Order(fmt.Sprintf("o.name %s, d.name %s", dir, dir))

			case "vehicle":
				// sort ตามทะเบียนรถ
				dataQuery = dataQuery.
					Joins("JOIN vehicles v ON trips.vehicle_id = v.id").
					Order(fmt.Sprintf("v.license_plate %s", dir))

			case "driver_name":
				dataQuery = dataQuery.
					Joins("LEFT JOIN trip_staffs tsd ON trips.id = tsd.trip_id AND tsd.role = ?", "driver").
					Joins("LEFT JOIN staffs sd ON tsd.staff_id = sd.id").
					Order(fmt.Sprintf("sd.name %s", dir))

			case "attendant_name":
				dataQuery = dataQuery.
					Joins("LEFT JOIN trip_staffs tsa ON trips.id = tsa.trip_id AND tsa.role = ?", "attendant").
					Joins("LEFT JOIN staffs sa ON tsa.staff_id = sa.id").
					Order(fmt.Sprintf("sa.name %s", dir))

			default:
				dataQuery = dataQuery.Order(fmt.Sprintf("trips.%s %s", field, dir))
			}
		}
	}
	if err := r.preload(dataQuery).Find(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get trips: %w", err)
	}
	return items, int(total), nil
}

func (r *TripRepository) GetByID(id uint) (*models.Trip, error) {
	var t models.Trip
	if err := r.preload(r.db).First(&t, id).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *TripRepository) Update(t *models.Trip) (*models.Trip, error) {
	tx := r.db.Model(&models.Trip{}).
		Where("id = ?", t.ID).
		Updates(map[string]any{
			"route_id":            t.RouteID,
			"vehicle_id":          t.VehicleID,
			"departure_timestamp": t.DepartureTimestamp,
			"base_price":          t.BasePrice,
			"seat_count":          t.SeatCount,
		})
	if tx.Error != nil {
		return nil, fmt.Errorf("failed to update trip: %w", tx.Error)
	}

	var out models.Trip
	if err := r.preload(r.db).First(&out, t.ID).Error; err != nil {
		return nil, fmt.Errorf("updated but failed to load relations: %w", err)
	}
	return &out, nil
}

func (r *TripRepository) DeleteByID(id uint) error {
	if err := r.db.Delete(&models.Trip{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete trip: %w", err)
	}
	return nil
}

// [ADDED] bulk delete
func (r *TripRepository) DeleteByIDs(ids []uint) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	tx := r.db.Delete(&models.Trip{}, ids)
	if tx.Error != nil {
		return 0, fmt.Errorf("failed to delete trips: %w", tx.Error)
	}
	return tx.RowsAffected, nil
}

// only preload vehicle
func (r *TripRepository) GetWithVehicle(id uint) (*models.Trip, error) {
	var t models.Trip
	if err := r.db.Preload("Vehicle").First(&t, id).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *TripRepository) DecrementSeatCount(id uint, amount int) error {
	return r.db.Model(&models.Trip{}).
		Where("id = ?", id).
		UpdateColumn("seat_count", gorm.Expr("seat_count - ?", amount)).Error
}

func (r *TripRepository) IncrementSeatCount(id uint, amount int) error {
	return r.db.Model(&models.Trip{}).
		Where("id = ?", id).
		UpdateColumn("seat_count", gorm.Expr("seat_count + ?", amount)).Error
}

// ListByVehicle ดึงทุกรอบของรถคันที่ระบุ (พร้อม preload ความสัมพันธ์)
func (r *TripRepository) ListByVehicle(vehicleID uint) ([]models.Trip, error) {
	var items []models.Trip
	q := r.db.Model(&models.Trip{}).Where("vehicle_id = ?", vehicleID)
	q = r.preload(q)
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

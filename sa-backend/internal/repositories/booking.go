package repositories

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type BookingRepository struct {
	db           *gorm.DB
	queryFactory *dynamicquery.QueryFactory
}

func NewBookingRepository(db *gorm.DB, queryFactory *dynamicquery.QueryFactory) *BookingRepository {
	return &BookingRepository{
		db:           db,
		queryFactory: queryFactory,
	}
}

func (r *BookingRepository) WithTx(tx *gorm.DB) *BookingRepository {
	if tx == nil {
		return r
	}
	return &BookingRepository{
		db:           tx,
		queryFactory: r.queryFactory.WithTx(tx),
	}
}

func (r *BookingRepository) Create(booking *models.Booking) (*models.Booking, error) {
	if err := r.db.Create(booking).Error; err != nil {
		return nil, fmt.Errorf("failed to create bookings: %w", err)
	}
	return booking, nil
}

func (r *BookingRepository) GetByID(id uint) (*models.Booking, error) {
	var booking models.Booking
	if err := r.preload(r.db).First(&booking, id).Error; err != nil {
		return nil, fmt.Errorf("failed to get bookings by id %d: %w", id, err)
	}
	return &booking, nil
}

func (r *BookingRepository) GetUserByID(userID uint) ([]*models.Booking, error) {
	var bookings []*models.Booking
	if err := r.preload(r.db).Find(&bookings, "user_id = ?", userID).Error; err != nil {
		return nil, fmt.Errorf("failed to get bookings by user id %d: %w", userID, err)
	}
	return bookings, nil
}

func (r *BookingRepository) GetAll(option *dynamicquery.QueryOption) ([]*models.Booking, int, error) {
	if option == nil {
		option = &dynamicquery.QueryOption{}
	}

	var bookings []*models.Booking
	var total int64

	builder := r.queryFactory.ForModel(models.Booking{}).
		WithFilter(option.Filter)

	countQuery, err := builder.Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count bookings: %w", err)
	}
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count bookings: %w", err)
	}

	dataQuery, err := builder.
		WithOrdering(option.Order).
		WithPagination(option.Pagination).
		Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get bookings: %w", err)
	}
	if err := r.preload(dataQuery).Find(&bookings).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get bookings: %w", err)
	}

	return bookings, int(total), nil
}

func (r *BookingRepository) Update(id uint, values map[string]any) (*models.Booking, error) {
	var booking models.Booking
	res := r.db.Model(&booking).Clauses(clause.Returning{}).Where("id = ?", id).Updates(values)

	if res.Error != nil {
		return nil, fmt.Errorf("failed to update bookings %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, fmt.Errorf("failed to update bookings %d: %w", id, gorm.ErrRecordNotFound)
	}

	return &booking, nil
}

func (r *BookingRepository) DeleteByID(id uint) error {
	return r.DeleteByIDs([]uint{id})
}

func (r *BookingRepository) DeleteByIDs(ids []uint) error {
	res := r.db.Delete(&models.Booking{}, ids)

	if res.Error != nil {
		return fmt.Errorf("failed to delete bookings %v: %w", ids, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("failed to delete bookings %v: %w", ids, gorm.ErrRecordNotFound)
	}

	return nil
}

// GetSubtotal คืนค่า Subtotal ของการจอง เพื่อใช้คำนวณส่วนลด/ยอดสุทธิฝั่ง Payment
func (r *BookingRepository) GetSubtotal(bookingID uint) (float64, error) {
	var b models.Booking
	if err := r.db.Select("subtotal").First(&b, bookingID).Error; err != nil {
		return 0, fmt.Errorf("failed to get subtotal for booking %d: %w", bookingID, err)
	}
	return b.Subtotal, nil
}

func (r *BookingRepository) preload(q *gorm.DB) *gorm.DB {
	return q.
		Preload("User").
		Preload("User.Passenger").
		Preload("Trip").
		Preload("Trip.Route").
		Preload("Trip.Route.Origin").
		Preload("Trip.Route.Destination").
		Preload("Payment")
}

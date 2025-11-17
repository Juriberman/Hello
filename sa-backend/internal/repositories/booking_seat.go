package repositories

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type BookingSeatRepository struct {
	db           *gorm.DB
	queryFactory *dynamicquery.QueryFactory
}

func NewBookingSeatsRepository(db *gorm.DB, queryFactory *dynamicquery.QueryFactory) *BookingSeatRepository {
	return &BookingSeatRepository{
		db:           db,
		queryFactory: queryFactory,
	}
}

func (r *BookingSeatRepository) WithTx(tx *gorm.DB) *BookingSeatRepository {
	if tx == nil {
		return r
	}
	return &BookingSeatRepository{
		db:           tx,
		queryFactory: r.queryFactory.WithTx(tx),
	}
}

func (r *BookingSeatRepository) Create(bookingseats *models.BookingSeat) (*models.BookingSeat, error) {
	if err := r.db.Create(bookingseats).Error; err != nil {
		return nil, fmt.Errorf("failed to create booking_seat: %w", err)
	}
	return bookingseats, nil
}

func (r *BookingSeatRepository) GetByID(id uint) (*models.BookingSeat, error) {
	var bookingseats models.BookingSeat
	if err := r.db.First(&bookingseats, id).Error; err != nil {
		return nil, fmt.Errorf("failed to get booking_seat by id %d: %w", id, err)
	}
	return &bookingseats, nil
}

func (r *BookingSeatRepository) GetAll(option *dynamicquery.QueryOption) ([]*models.BookingSeat, int, error) {
	if option == nil {
		option = &dynamicquery.QueryOption{}
	}

	var bookingseats []*models.BookingSeat
	var total int64

	builder := r.queryFactory.ForModel(models.BookingSeat{}).
		WithFilter(option.Filter)

	countQuery, err := builder.Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count booking_seat: %w", err)
	}
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count booking_seat: %w", err)
	}

	dataQuery, err := builder.
		WithOrdering(option.Order).
		WithPagination(option.Pagination).
		Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get booking_seat: %w", err)
	}
	if err := dataQuery.Find(&bookingseats).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get booking_seat: %w", err)
	}

	return bookingseats, int(total), nil
}

func (r *BookingSeatRepository) Update(id uint, values map[string]any) (*models.BookingSeat, error) {
	var bookingseats models.BookingSeat
	res := r.db.Model(&bookingseats).Clauses(clause.Returning{}).Where("id = ?", id).Updates(values)

	if res.Error != nil {
		return nil, fmt.Errorf("failed to update booking_seat %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, fmt.Errorf("failed to update booking_seat %d: %w", id, gorm.ErrRecordNotFound)
	}

	return &bookingseats, nil
}

func (r *BookingSeatRepository) DeleteByID(id uint) error {
	return r.DeleteByIDs([]uint{id})
}

func (r *BookingSeatRepository) DeleteByIDs(ids []uint) error {
	res := r.db.Delete(&models.BookingSeat{}, ids)

	if res.Error != nil {
		return fmt.Errorf("failed to delete booking_seat %v: %w", ids, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("failed to delete booking_seat %v: %w", ids, gorm.ErrRecordNotFound)
	}

	return nil
}

func (r *BookingSeatRepository) GetAllByTripID(tripID uint) ([]*models.BookingSeat, error) {
	var bookingSeats []*models.BookingSeat
	err := r.db.Joins("Booking").Where("Booking.trip_id = ?", tripID).Find(&bookingSeats).Error
	if err != nil {
		return nil, err
	}
	return bookingSeats, nil
}

func (r *BookingSeatRepository) GetAllByBookingID(bookingID uint) ([]*models.BookingSeat, error) {
	var bookingSeats []*models.BookingSeat
	err := r.db.Preload("Seat").Preload("Passenger").Where("booking_id = ?", bookingID).Find(&bookingSeats).Error
	if err != nil {
		return nil, err
	}
	return bookingSeats, nil
}

// eg.
//
//	{ "A2": "booked", "A3": "booked", "B4": "booked", "C5": "pending", "D6": "booked", }
func (r *BookingSeatRepository) GetBookedSeatsForTrip(tripID uint) (map[string]string, error) {
	bookedSeats := make(map[string]string)

	var bookingSeats []models.BookingSeat
	err := r.db.
		Joins("Seat").
		Joins("Booking").
		Where("Booking.trip_id = ? AND Booking.status IN (?)", tripID,
			[]string{models.BookingPending, models.BookingConfirmed, models.BookingDrafting}).
		Find(&bookingSeats).Error
	if err != nil {
		return nil, err
	}

	for _, bs := range bookingSeats {
		status := "booked"
		if bs.Booking.Status == models.BookingPending {
			status = "pending"
		}
		bookedSeats[bs.Seat.Name] = status
	}

	return bookedSeats, nil
}

func (r *BookingSeatRepository) CountByBookingID(bookingID uint) (int, error) {
	var total int64

	err := r.db.
		Model(&models.BookingSeat{}).
		Where("booking_id = ? ", bookingID).
		Count(&total).Error
	if err != nil {
		return 0, err
	}

	return int(total), nil
}

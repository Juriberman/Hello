package services

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
)

type BookingSeatService struct {
	bookingSeatsRepo *repositories.BookingSeatRepository
}

func NewBookingSeatService(bookingSeatsRepo *repositories.BookingSeatRepository) *BookingSeatService {
	return &BookingSeatService{
		bookingSeatsRepo: bookingSeatsRepo,
	}
}

type CreateBookingSeatParam struct {
	BookingID   uint
	PassengerID uint
	SeatID      uint
}

type UpdateBookingSeatParam struct {
	BookingID   *uint
	PassengerID *uint
	SeatID      *uint
}

func (s *BookingSeatService) CreateBookingSeat(p CreateBookingSeatParam) (*models.BookingSeat, error) {
	row := &models.BookingSeat{
		BookingID:   p.BookingID,
		PassengerID: p.PassengerID,
		SeatID:      p.SeatID,
	}
	out, err := s.bookingSeatsRepo.Create(row)
	if err != nil {
		return nil, fmt.Errorf("failed to create booking seat: %w", err)
	}
	return out, nil
}

func (s *BookingSeatService) GetBookingSeat(id uint) (*models.BookingSeat, error) {
	return s.bookingSeatsRepo.GetByID(id)
}

func (s *BookingSeatService) GetBookingSeats(option *dynamicquery.QueryOption) ([]*models.BookingSeat, int, error) {
	return s.bookingSeatsRepo.GetAll(option)
}

func (s *BookingSeatService) UpdateBookingSeat(id uint, p UpdateBookingSeatParam) (*models.BookingSeat, error) {
	values := map[string]any{}

	if p.BookingID != nil {
		values["BookingID"] = p.BookingID
	}
	if p.PassengerID != nil {
		values["PassengerID"] = p.PassengerID
	}
	if p.SeatID != nil {
		values["SeatID"] = p.SeatID
	}

	if len(values) == 0 {
		return s.bookingSeatsRepo.GetByID(id)
	}
	return s.bookingSeatsRepo.Update(id, values)
}

func (s *BookingSeatService) DeleteBookingSeat(id uint) error {
	return s.bookingSeatsRepo.DeleteByID(id)
}

func (s *BookingSeatService) DeleteBookingSeats(ids []uint) error {
	return s.bookingSeatsRepo.DeleteByIDs(ids)
}

package services

import (
	"context"
	"fmt"
	"time"

	"github.com/mairuu/sa-backend/internal/events"
	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	"github.com/mairuu/sa-backend/pkg/bus"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
)

type BookingService struct {
	bus                    *bus.Bus
	passengerRepo          *repositories.PassengerRepository
	seatRepo               *repositories.SeatRepository
	tripRepo               *repositories.TripRepository
	bookingRepo            *repositories.BookingRepository
	tripStaffRepo          *repositories.TripStaffRepository
	bookingSeatRepo        *repositories.BookingSeatRepository
	promotionService       *PromotionService
	promotionUseageService *PromotionUsageService
}

func NewBookingService(
	bus *bus.Bus,
	passengerRepo *repositories.PassengerRepository,
	seatRepo *repositories.SeatRepository,
	tripRepo *repositories.TripRepository,
	bookingRepo *repositories.BookingRepository,
	tripStaffRepo *repositories.TripStaffRepository,
	bookingSeatRepo *repositories.BookingSeatRepository,
	promotionSservice *PromotionService,
	promotionUseageService *PromotionUsageService,
) *BookingService {
	s := &BookingService{
		bus:                    bus,
		passengerRepo:          passengerRepo,
		seatRepo:               seatRepo,
		tripRepo:               tripRepo,
		bookingRepo:            bookingRepo,
		tripStaffRepo:          tripStaffRepo,
		bookingSeatRepo:        bookingSeatRepo,
		promotionService:       promotionSservice,
		promotionUseageService: promotionUseageService,
	}
	s.subscribeToEvents()
	return s
}

func (s *BookingService) subscribeToEvents() {
	bus.SubscribeFunc(s.bus, s.handlePaymentCompleted)
	bus.SubscribeFunc(s.bus, s.handlePaymentFailed)
}

type CreateBookingParam struct {
	UserID        *uint
	TripID        uint
	Status        string
	Subtotal      float64
	DiscountTotal float64
	FinalTotal    float64
}

type UpdateBookingParam struct {
	UserID        *uint
	TripID        *uint
	Status        *string
	Subtotal      *float64
	DiscountTotal *float64
	FinalTotal    *float64
}

func (s *BookingService) CreateBooking(param CreateBookingParam) (*models.Booking, error) {
	booking, err := s.bookingRepo.Create(&models.Booking{
		UserID:        param.UserID,
		TripID:        param.TripID,
		Status:        param.Status,
		Subtotal:      param.Subtotal,
		DiscountTotal: param.DiscountTotal,
		FinalTotal:    param.FinalTotal,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create booking: %w", err)
	}
	return booking, nil
}

func (s *BookingService) GetBooking(id uint) (*models.Booking, error) {
	return s.bookingRepo.GetByID(id)
}

func (s *BookingService) GetBookingsByUserID(userID uint) ([]*models.Booking, error) {
	return s.bookingRepo.GetUserByID(userID)
}

func (s *BookingService) GetBookings(option *dynamicquery.QueryOption) ([]*models.Booking, int, error) {
	return s.bookingRepo.GetAll(option)
}

func (s *BookingService) UpdateBooking(id uint, updates UpdateBookingParam) (*models.Booking, error) {
	values := map[string]any{}

	if updates.UserID != nil {
		values["UserID"] = updates.UserID
	}
	if updates.TripID != nil {
		values["TripID"] = updates.TripID
	}
	if updates.Status != nil {
		values["Status"] = *updates.Status
	}
	if updates.Subtotal != nil {
		values["Subtotal"] = *updates.Subtotal
	}
	if updates.DiscountTotal != nil {
		values["DiscountTotal"] = *updates.DiscountTotal
	}
	if updates.FinalTotal != nil {
		values["FinalTotal"] = *updates.FinalTotal
	}

	if len(values) == 0 {
		return s.bookingRepo.GetByID(id)
	}

	return s.bookingRepo.Update(id, values)
}

func (s *BookingService) DeleteBooking(id uint) error {
	return s.bookingRepo.DeleteByID(id)
}

func (s *BookingService) DeleteBookings(ids []uint) error {
	return s.bookingRepo.DeleteByIDs(ids)
}

type BookingSummary struct {
	Booking *models.Booking       `json:"booking"`
	Seats   []*models.BookingSeat `json:"seats"`
	Staffs  []models.TripStaff    `json:"staffs"`
}

func (s *BookingService) GetGetBookingSummary(id uint) (*BookingSummary, error) {
	booking, err := s.bookingRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	bookingSeats, err := s.bookingSeatRepo.GetAllByBookingID(id)
	if err != nil {
		return nil, err
	}
	staffs, err := s.tripStaffRepo.FindByTrip(booking.TripID)
	if err != nil {
		return nil, err
	}

	return &BookingSummary{
		Booking: booking,
		Seats:   bookingSeats,
		Staffs:  staffs,
	}, nil
}

type CreateAsyncBookingRequest struct {
	UserID     *uint                  `json:"user_id"`
	TripID     uint                   `json:"trip_id" binding:"required"`
	Passengers []PassengerBookingInfo `json:"passengers" binding:"required"`
}

type PassengerBookingInfo struct {
	SeatID    uint   `json:"seat_id" binding:"required"`
	Name      string `json:"name" binding:"required"`
	Phone     string `json:"phone" binding:"required"`
	CitizenID string `json:"citizen_id" binding:"required"`
}

func (s *BookingService) DraftBooking(ctx context.Context, req CreateAsyncBookingRequest) (*models.Booking, error) {
	trip, err := s.tripRepo.GetByID(req.TripID)
	if err != nil {
		return nil, err
	}

	// 1. validate seats
	if err := s.validateSeats(req.Passengers, trip.VehicleID, req.TripID); err != nil {
		return nil, err
	}

	// 2. create or update passengers
	passengerSeats, err := s.preparePassengers(req.Passengers)
	if err != nil {
		return nil, err
	}

	// 3. create booking
	seatCount := len(passengerSeats)
	if seatCount == 0 {
		return nil, fmt.Errorf("no passengers provided")
	}

	subtotal := trip.BasePrice * float64(seatCount)
	discountTotal := 0.0
	finalTotal := subtotal - discountTotal

	booking, err := s.CreateBooking(CreateBookingParam{
		UserID:        req.UserID,
		TripID:        req.TripID,
		Status:        models.BookingDrafting,
		Subtotal:      subtotal,
		DiscountTotal: discountTotal,
		FinalTotal:    finalTotal,
	})
	if err != nil {
		return nil, err
	}

	// 4. reserve seats
	if err := s.reserveSeats(booking.ID, passengerSeats); err != nil {
		return nil, err
	}

	if err := s.tripRepo.DecrementSeatCount(booking.TripID, len(passengerSeats)); err != nil {
		return nil, err
	}

	bus.PublishAsync(s.bus, context.Background(), "booking-service", events.BookingCreatedPayload{
		BookingID: booking.ID,
		TripID:    trip.ID,
	})

	return booking, nil
}

type FinalizeBookingRequest struct {
	BookingID     uint
	PromotionCode *string
}

func (s *BookingService) FinalizeBooking(ctx context.Context, req FinalizeBookingRequest) (*models.Booking, error) {
	if req.PromotionCode != nil && *req.PromotionCode != "" {
		_, err := s.promotionUseageService.UsePromotion(UsePromotionInput{
			BookingID:     req.BookingID,
			PromotionCode: *req.PromotionCode,
		})
		if err != nil {
			return nil, err
		}
	}

	status := models.BookingPending
	booking, err := s.UpdateBooking(req.BookingID, UpdateBookingParam{
		Status: &status,
	})
	if err != nil {
		return nil, err
	}

	bus.PublishAsync(s.bus, context.Background(), "booking-service", events.BookingFinalizedPayload{
		BookingID: booking.ID,
		TripID:    booking.TripID,
	})

	return booking, err
}

func (s *BookingService) ApplyPromotionCode(ctx context.Context, bookingID uint, code string) (*models.Booking, *models.Promotion, error) {
	if s.promotionService == nil {
		return nil, nil, fmt.Errorf("promotion service is not initialized")
	}

	booking, err := s.GetBooking(bookingID)
	if err != nil {
		return nil, nil, fmt.Errorf("get booking: %w", err)
	}
	if booking.Status != models.BookingDrafting {
		return nil, nil, fmt.Errorf("promotion can only be applied when booking is DRAFTING")
	}

	discount, promo, err := s.promotionService.ValidateAndComputeDiscount(code, booking.Subtotal, time.Now())
	if err != nil {
		return nil, nil, err
	}

	newFinal := booking.Subtotal - discount
	if newFinal < 0 {
		newFinal = 0
	}

	updated, err := s.UpdateBooking(booking.ID, UpdateBookingParam{
		DiscountTotal: &discount,
		FinalTotal:    &newFinal,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("update booking totals: %w", err)
	}

	return updated, promo, nil
}

func (s *BookingService) validateSeats(passengers []PassengerBookingInfo, vehicleID, tripID uint) error {
	// check seat existence and ownership
	for _, p := range passengers {
		seat, err := s.seatRepo.GetByID(p.SeatID)
		if err != nil {
			return err
		}
		if seat.VehicleID != vehicleID {
			return fmt.Errorf("seat %d does not belong to vehicle %d", p.SeatID, vehicleID)
		}
	}

	// check availability
	bookedSeats, err := s.bookingSeatRepo.GetAllByTripID(tripID)
	if err != nil {
		return err
	}
	bookedMap := make(map[uint]*models.BookingSeat)
	for _, seat := range bookedSeats {
		bookedMap[seat.SeatID] = seat
	}

	for _, p := range passengers {
		if b, exists := bookedMap[p.SeatID]; exists && b.Booking.Status != models.BookingCanceled {
			return fmt.Errorf("seat %d is not available", p.SeatID)
		}
	}
	return nil
}

type passengerSeat struct {
	passengerID uint
	seatID      uint
}

func (s *BookingService) preparePassengers(passengers []PassengerBookingInfo) ([]passengerSeat, error) {
	var result []passengerSeat

	for _, p := range passengers {
		passenger, err := s.passengerRepo.UpsertByCitizenID(&models.Passenger{
			Name:      p.Name,
			Phone:     p.Phone,
			CitizenID: p.CitizenID,
			StatusID:  1,
		})
		if err != nil {
			return nil, err
		}

		result = append(result, passengerSeat{
			passengerID: passenger.ID,
			seatID:      p.SeatID,
		})
	}

	return result, nil
}

// reserveSeats creates booking-seat records.
func (s *BookingService) reserveSeats(bookingID uint, passengerSeats []passengerSeat) error {
	for _, ps := range passengerSeats {
		_, err := s.bookingSeatRepo.Create(&models.BookingSeat{
			BookingID:   bookingID,
			PassengerID: ps.passengerID,
			SeatID:      ps.seatID,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *BookingService) handlePaymentCompleted(ctx context.Context, event bus.Event[events.PaymentCompletedPayload]) error {
	status := models.BookingConfirmed
	booking, err := s.UpdateBooking(event.Payload.BookingID, UpdateBookingParam{
		Status: &status,
	})
	if err != nil {
		return fmt.Errorf("failed to update booking: %w", err)
	}

	bus.PublishAsync(s.bus, ctx, "booking-service", events.BookingConfirmedPayload{
		BookingID: booking.ID,
		TripID:    booking.TripID,
	})
	return nil
}

func (s *BookingService) handlePaymentFailed(ctx context.Context, event bus.Event[events.PaymentFailedPayload]) error {
	status := models.BookingCanceled
	booking, err := s.UpdateBooking(event.Payload.BookingID, UpdateBookingParam{
		Status: &status,
	})
	if err != nil {
		return fmt.Errorf("failed to update booking: %w", err)
	}

	count, err := s.bookingSeatRepo.CountByBookingID(event.Payload.BookingID)
	if err != nil {
		return err
	}

	err = s.tripRepo.IncrementSeatCount(booking.TripID, count)
	if err != nil {
		return err
	}

	bus.Publish(s.bus, ctx, "booking-service", events.BookingFailedPayload{
		BookingID: booking.ID,
		TripID:    booking.TripID,
	})
	return nil
}

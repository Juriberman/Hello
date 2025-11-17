package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/mairuu/sa-backend/internal/events"
	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	"github.com/mairuu/sa-backend/pkg/bus"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
)

type PaymentService struct {
	bus           *bus.Bus
	repo          *repositories.PaymentRepository
	bookingRepo   *repositories.BookingRepository
	promotionRepo *repositories.PromotionRepository
}

const (
	PaymentPending   = "PENDING"
	PaymentPaid      = "PAID"
	PaymentFailed    = "FAILED"
	PaymentCancelled = "CANCELLED"

	PaymentIntentSucceeded = "SUCCEED"
	PaymentIntentCancel    = "CANCEL"
)

func NewPaymentService(
	bus *bus.Bus,
	repo *repositories.PaymentRepository,
	bookingRepo *repositories.BookingRepository,
	promotionRepo *repositories.PromotionRepository,
) *PaymentService {
	s := &PaymentService{
		bus:           bus,
		repo:          repo,
		bookingRepo:   bookingRepo,
		promotionRepo: promotionRepo,
	}
	s.subscribeToEvents()
	return s
}

func (s *PaymentService) subscribeToEvents() {
	bus.SubscribeFunc(s.bus, s.handleBookingFinalized)
}

type CreatePaymentInput struct {
	BookingID     uint     `json:"booking_id"`
	Amount        *float64 `json:"amount"`
	PaymentStatus *string  `json:"payment_status"`
}

func (s *PaymentService) CreatePayment(in CreatePaymentInput) (*models.Payment, error) {
	if in.BookingID == 0 {
		return nil, errors.New("booking_id is required")
	}
	booking, err := s.repo.GetBooking(in.BookingID)
	if err != nil {
		return nil, fmt.Errorf("get booking: %w", err)
	}

	amount := chooseAmount(booking)
	if in.Amount != nil {
		if *in.Amount <= 0 {
			return nil, errors.New("amount must be > 0")
		}
		amount = *in.Amount
	}
	status := PaymentPending
	if in.PaymentStatus != nil {
		ns := normalizePaymentStatus(*in.PaymentStatus)
		if !isValidPaymentStatus(ns) {
			return nil, fmt.Errorf("invalid payment_status: %s", *in.PaymentStatus)
		}
		status = ns
	}

	p := &models.Payment{
		BookingID:     in.BookingID,
		Amount:        amount,
		PaymentStatus: status,
	}

	bus.PublishAsync(s.bus, context.Background(), "payment-service", events.PaymentCreatedPayload{
		PaymentID: p.ID,
		BookingID: p.BookingID,
		Amount:    p.Amount,
		Status:    status,
	})

	return s.repo.Create(p)
}

func (s *PaymentService) GetPayment(id uint) (*models.Payment, error) {
	return s.repo.GetByID(id)
}

func (s *PaymentService) GetPayments(opt *dynamicquery.QueryOption) ([]models.Payment, int, error) {
	return s.repo.GetAll(opt)
}

func (s *PaymentService) GetPaymentsPage(page, pageSize int) ([]models.Payment, int, error) {
	var opt dynamicquery.QueryOption
	opt.Pagination.Page = page
	opt.Pagination.PageSize = pageSize
	return s.repo.GetAll(&opt)
}

type UpdatePaymentInput struct {
	Amount        *float64 `json:"amount"`
	PaymentStatus *string  `json:"payment_status"`
}

func (s *PaymentService) UpdatePayment(id uint, in UpdatePaymentInput) (*models.Payment, error) {
	current, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	updates := map[string]any{}

	if in.Amount != nil {
		if *in.Amount <= 0 {
			return nil, errors.New("amount must be > 0")
		}
		updates["amount"] = *in.Amount
	}

	var setStatus string
	if in.PaymentStatus != nil {
		ns := normalizePaymentStatus(*in.PaymentStatus)
		if !isValidPaymentStatus(ns) {
			return nil, fmt.Errorf("invalid payment_status: %s", *in.PaymentStatus)
		}
		if current.PaymentStatus == PaymentPaid && ns != PaymentPaid {
			return nil, errors.New("payment already PAID; status cannot be changed")
		}
		updates["payment_status"] = ns
		setStatus = ns
	}
	if len(updates) == 0 {
		return current, nil
	}

	updated, err := s.repo.Update(id, updates)
	if err != nil {
		return nil, err
	}

	if setStatus == PaymentPaid {
		if err := s.repo.UpdateBookingStatus(updated.BookingID, models.BookingConfirmed); err != nil {
			return nil, fmt.Errorf("update booking status to CONFIRMED: %w", err)
		}
	}

	return updated, nil
}

func (s *PaymentService) DeletePayment(id uint) error {
	return s.repo.Delete(id)
}

func (s *PaymentService) DeletePayments(ids []uint) error {
	for _, id := range ids {
		if err := s.repo.Delete(id); err != nil {
			return err
		}
	}
	return nil
}

type ProcessPaymentInput struct {
	Intent    string `json:"intent"`
	BookingID uint   `json:"booking_id"`
}

func (s *PaymentService) ProcessPayment(input ProcessPaymentInput) error {
	intent := normalizePaymentIntent(input.Intent)
	if !isValidPaymentIntent(intent) {
		return fmt.Errorf("%s is not a valid payment intent", intent)
	}

	p, err := s.repo.GetByBookingID(input.BookingID)
	if err != nil {
		return err
	}

	if p.PaymentStatus != PaymentPending {
		return fmt.Errorf("payment status is not PENDING")
	}

	if intent == PaymentIntentCancel {
		status := PaymentCancelled
		payment, err := s.UpdatePayment(p.ID, UpdatePaymentInput{
			PaymentStatus: &status,
		})
		if err != nil {
			return err
		}

		bus.PublishAsync(s.bus, context.Background(), "payment-service", events.PaymentFailedPayload{
			PaymentID: payment.ID,
			BookingID: payment.BookingID,
			Amount:    payment.Amount,
		})
		return nil
	}

	if intent == PaymentIntentSucceeded {
		status := PaymentPaid
		payment, err := s.UpdatePayment(p.ID, UpdatePaymentInput{
			PaymentStatus: &status,
		})
		if err != nil {
			return err
		}

		bus.PublishAsync(s.bus, context.Background(), "payment-service", events.PaymentCompletedPayload{
			PaymentID: payment.ID,
			BookingID: payment.BookingID,
			Amount:    payment.Amount,
		})
		return nil
	}

	return fmt.Errorf("unhandled payment intent %s", intent)
}

func normalizePaymentStatus(s string) string {
	switch strings.ToUpper(s) {
	case PaymentPending:
		return PaymentPending
	case PaymentPaid:
		return PaymentPaid
	case PaymentFailed:
		return PaymentFailed
	case PaymentCancelled:
		return PaymentCancelled
	}
	return s
}

func normalizePaymentIntent(s string) string {
	switch strings.ToUpper(s) {
	case PaymentIntentSucceeded:
		return PaymentIntentSucceeded
	case PaymentIntentCancel:
		return PaymentIntentCancel
	}
	return s
}

func isValidPaymentStatus(s string) bool {
	switch s {
	case PaymentPending, PaymentPaid, PaymentFailed, PaymentCancelled:
		return true
	}
	return false
}

func isValidPaymentIntent(s string) bool {
	switch s {
	case PaymentIntentSucceeded, PaymentIntentCancel:
		return true
	}
	return false
}

// ใช้ FinalTotal หากมี (>0) ไม่งั้นใช้ Subtotal
func chooseAmount(b *models.Booking) float64 {
	if b.FinalTotal > 0 {
		return b.FinalTotal
	}
	if b.Subtotal > 0 {
		return b.Subtotal
	}
	return 0
}

func (s *PaymentService) handleBookingFinalized(ctx context.Context, event bus.Event[events.BookingFinalizedPayload]) error {
	_, err := s.CreatePayment(CreatePaymentInput{
		BookingID: event.Payload.BookingID,
	})
	return err
}

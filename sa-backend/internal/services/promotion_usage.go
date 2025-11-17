package services

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	"gorm.io/gorm"
)

type PromotionUsageService struct {
	repoPU *repositories.PromotionUsageRepository
	repoP  *repositories.PromotionRepository // optional butมีไว้สำหรับเมธอดที่ต้องใช้ repo เดิม
}

func NewPromotionUsageService(puRepo *repositories.PromotionUsageRepository, pRepo *repositories.PromotionRepository) *PromotionUsageService {
	return &PromotionUsageService{repoPU: puRepo, repoP: pRepo}
}

type UsePromotionInput struct {
	BookingID     uint   `json:"booking_id" binding:"required"`
	PromotionCode string `json:"promotion_code" binding:"required"`
}

type UsePromotionResult struct {
	Usage   *models.PromotionUsage `json:"usage"`
	Booking *models.Booking        `json:"booking"`
}

// กติกา: ลดจาก Booking.Subtotal ถ้า Subtotal==0 ให้ fallback ไปที่ Booking.Amount
func baseSubtotal(b *models.Booking) float64 {
	if b.Subtotal > 0 {
		return b.Subtotal
	}
	return 0
}

func computeDiscount(subtotal float64, p *models.Promotion) (discount float64) {
	switch strings.ToLower(string(p.DiscountType)) {
	case string(models.DiscountPercent):
		discount = subtotal * p.DiscountValue / 100.0
	case string(models.DiscountFixed):
		discount = p.DiscountValue
	default:
		discount = 0
	}
	// ไม่ให้ติดลบ/เกิน subtotal
	if discount < 0 {
		discount = 0
	}
	discount = math.Min(discount, subtotal)
	return
}

func (s *PromotionUsageService) UsePromotion(in UsePromotionInput) (*UsePromotionResult, error) {
	// โหลด booking + promotion
	booking, err := s.repoPU.GetBookingByID(in.BookingID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("booking not found")
		}
		return nil, err
	}

	promo, err := s.repoPU.GetPromotionByCode(in.PromotionCode)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("promotion not found")
		}
		return nil, err
	}

	// ตรวจสอบสถานะ promotion
	now := time.Now()
	if !promo.IsActive {
		return nil, errors.New("promotion is not active")
	}
	if promo.StartsAt != nil && now.Before(*promo.StartsAt) {
		return nil, errors.New("promotion not started yet")
	}
	if promo.EndsAt != nil && now.After(*promo.EndsAt) {
		return nil, errors.New("promotion expired")
	}
	if promo.UsageLimit != nil && promo.UseCount >= *promo.UsageLimit {
		return nil, errors.New("promotion usage limit reached")
	}

	// ตรวจว่ามีการใช้คูปองกับ booking นี้อยู่ก่อนหรือไม่
	existing, err := s.repoPU.GetByBookingID(in.BookingID)
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	subtotal := baseSubtotal(booking)
	discount := computeDiscount(subtotal, promo)
	final := subtotal - discount

	// ทำในทรานแซกชัน
	err = s.repoPU.WithTx(func(tx *gorm.DB) error {
		// 1) บันทึก/อัปเดต promotion_usage
		if existing != nil && existing.ID != 0 {
			if err := tx.Model(&models.PromotionUsage{}).
				Where("id = ?", existing.ID).
				Updates(map[string]any{
					"promotion_code": in.PromotionCode,
					"used_at":        time.Now(),
				}).Error; err != nil {
				return err
			}
		} else {
			u := &models.PromotionUsage{
				BookingID:     in.BookingID,
				PromotionCode: in.PromotionCode,
				UsedAt:        time.Now(),
			}
			if err := tx.Create(u).Error; err != nil {
				return err
			}
			existing = u
		}

		// 2) อัปเดต Booking totals
		if err := tx.Model(&models.Booking{}).
			Where("id = ?", in.BookingID).
			Updates(map[string]any{
				"discount_total": discount,
				"final_total":    final,
			}).Error; err != nil {
			return err
		}

		// 3) เพิ่ม use_count ของ promotion
		if err := tx.Model(&models.Promotion{}).
			Where("id = ?", promo.ID).
			UpdateColumn("use_count", gorm.Expr("use_count + 1")).Error; err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	// โหลด booking ล่าสุด
	booking, _ = s.repoPU.GetBookingByID(in.BookingID)
	return &UsePromotionResult{
		Usage:   existing,
		Booking: booking,
	}, nil
}

func (s *PromotionUsageService) RemovePromotionFromBooking(bookingID uint) (*models.Booking, error) {
	// ตรวจว่ามี usage ไหม
	existing, err := s.repoPU.GetByBookingID(bookingID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("no promotion usage on this booking")
		}
		return nil, err
	}

	booking, err := s.repoPU.GetBookingByID(bookingID)
	if err != nil {
		return nil, err
	}
	subtotal := baseSubtotal(booking)

	// ทำในทรานแซกชัน: ลบ usage / ปรับยอด / ลด use_count
	err = s.repoPU.WithTx(func(tx *gorm.DB) error {
		if err := tx.Where("booking_id = ?", bookingID).Delete(&models.PromotionUsage{}).Error; err != nil {
			return err
		}
		if err := tx.Model(&models.Booking{}).
			Where("id = ?", bookingID).
			Updates(map[string]any{
				"discount_total": 0,
				"final_total":    subtotal,
			}).Error; err != nil {
			return err
		}
		if err := tx.Model(&models.Promotion{}).
			Where("promotion_code = ?", existing.PromotionCode).
			UpdateColumn("use_count", gorm.Expr("CASE WHEN use_count > 0 THEN use_count - 1 ELSE 0 END")).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return s.repoPU.GetBookingByID(bookingID)
}

func (s *PromotionUsageService) List(page, pageSize int) ([]models.PromotionUsage, int, error) {
	return s.repoPU.List(page, pageSize)
}

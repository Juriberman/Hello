package repositories

import (
	"fmt"
	"time"

	"github.com/mairuu/sa-backend/internal/models"
	"gorm.io/gorm"
)

type PromotionUsageRepository struct {
	db *gorm.DB
}

func NewPromotionUsageRepository(db *gorm.DB) *PromotionUsageRepository {
	return &PromotionUsageRepository{db: db}
}

func (r *PromotionUsageRepository) GetByID(id uint) (*models.PromotionUsage, error) {
	var u models.PromotionUsage
	if err := r.db.First(&u, id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

// มีได้ไม่เกิน 1 รายการต่อ booking (ตามคอนเซปต์)
func (r *PromotionUsageRepository) GetByBookingID(bookingID uint) (*models.PromotionUsage, error) {
	var u models.PromotionUsage
	if err := r.db.Where("booking_id = ?", bookingID).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *PromotionUsageRepository) Create(u *models.PromotionUsage) (*models.PromotionUsage, error) {
	if err := r.db.Create(u).Error; err != nil {
		return nil, fmt.Errorf("create promotion_usage: %w", err)
	}
	return u, nil
}

func (r *PromotionUsageRepository) Update(id uint, values map[string]any) (*models.PromotionUsage, error) {
	var u models.PromotionUsage
	u.ID = id
	if err := r.db.Model(&u).Updates(values).Error; err != nil {
		return nil, fmt.Errorf("update promotion_usage %d: %w", id, err)
	}
	if err := r.db.First(&u, id).Error; err != nil {
		return nil, fmt.Errorf("reload promotion_usage %d: %w", id, err)
	}
	return &u, nil
}

func (r *PromotionUsageRepository) DeleteByBookingID(bookingID uint) error {
	return r.db.Where("booking_id = ?", bookingID).Delete(&models.PromotionUsage{}).Error
}

func (r *PromotionUsageRepository) DeleteByID(id uint) error {
	return r.db.Delete(&models.PromotionUsage{}, id).Error
}

// ====== Booking helpers ======

func (r *PromotionUsageRepository) GetBookingByID(id uint) (*models.Booking, error) {
	var b models.Booking
	if err := r.db.First(&b, id).Error; err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *PromotionUsageRepository) UpdateBookingTotals(id uint, discount, final float64) error {
	return r.db.Model(&models.Booking{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"discount_total": discount,
			"final_total":    final,
		}).Error
}

// ====== Promotion helpers ======

func (r *PromotionUsageRepository) GetPromotionByCode(code string) (*models.Promotion, error) {
	var p models.Promotion
	if err := r.db.Where("promotion_code = ?", code).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PromotionUsageRepository) IncrementPromotionUseCount(id uint) error {
	return r.db.Model(&models.Promotion{}).
		Where("id = ?", id).
		UpdateColumn("use_count", gorm.Expr("use_count + 1")).Error
}

func (r *PromotionUsageRepository) DecrementPromotionUseCount(id uint) error {
	return r.db.Model(&models.Promotion{}).
		Where("id = ? AND use_count > 0", id).
		UpdateColumn("use_count", gorm.Expr("use_count - 1")).Error
}

// ====== TX ======

func (r *PromotionUsageRepository) WithTx(fn func(tx *gorm.DB) error) error {
	return r.db.Transaction(fn)
}

// ====== List (เบื้องต้น) ======

func (r *PromotionUsageRepository) List(page, pageSize int) ([]models.PromotionUsage, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	var total int64
	if err := r.db.Model(&models.PromotionUsage{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []models.PromotionUsage
	if err := r.db.
		Order("id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, int(total), nil
}

// Utility: now pointer
func NowPtr() *time.Time {
	t := time.Now()
	return &t
}

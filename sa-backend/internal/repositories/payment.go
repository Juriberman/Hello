package repositories

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
)

type PaymentRepository struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) Create(p *models.Payment) (*models.Payment, error) {
	if err := r.db.Create(p).Error; err != nil {
		return nil, fmt.Errorf("create payment: %w", err)
	}
	return p, nil
}

func (r *PaymentRepository) GetByID(id uint) (*models.Payment, error) {
	var p models.Payment
	if err := r.db.First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PaymentRepository) GetByBookingID(bookingID uint) (*models.Payment, error) {
	var p models.Payment
	if err := r.db.First(&p, "booking_id = ?", bookingID).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

// List ผ่าน dynamic_query (ถ้าต้องการ), แต่รองรับ nil แบบ fallback
func (r *PaymentRepository) GetAll(opt *dynamicquery.QueryOption) ([]models.Payment, int, error) {
	var total int64
	q := r.db.Model(&models.Payment{})
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page, pageSize := 1, 10
	if opt != nil {
		if opt.Pagination.Page > 0 {
			page = opt.Pagination.Page
		}
		if opt.Pagination.PageSize > 0 {
			pageSize = opt.Pagination.PageSize
		}
	}
	var rows []models.Payment
	if err := q.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, int(total), nil
}

func (r *PaymentRepository) Update(id uint, values map[string]any) (*models.Payment, error) {
	var p models.Payment
	p.ID = id
	if err := r.db.Model(&p).Updates(values).Error; err != nil {
		return nil, fmt.Errorf("update payment %d: %w", id, err)
	}
	if err := r.db.First(&p, id).Error; err != nil {
		return nil, fmt.Errorf("reload payment %d: %w", id, err)
	}
	return &p, nil
}

func (r *PaymentRepository) Delete(id uint) error {
	tx := r.db.Delete(&models.Payment{}, id)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// ===== helpers with Booking =====

func (r *PaymentRepository) GetBooking(id uint) (*models.Booking, error) {
	var b models.Booking
	if err := r.db.First(&b, id).Error; err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *PaymentRepository) UpdateBookingStatus(id uint, status string) error {
	return r.db.Model(&models.Booking{}).Where("id = ?", id).Update("status", status).Error
}

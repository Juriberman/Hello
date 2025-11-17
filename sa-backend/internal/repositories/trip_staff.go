package repositories

import (
	"github.com/mairuu/sa-backend/internal/models"
	"gorm.io/gorm"
)

type TripStaffRepository struct{ db *gorm.DB }

func NewTripStaffRepository(db *gorm.DB) *TripStaffRepository { return &TripStaffRepository{db} }

func (r *TripStaffRepository) WithTx(tx *gorm.DB) *TripStaffRepository {
	if tx == nil {
		return r
	}
	return &TripStaffRepository{
		db: tx,
	}
}

// ดึง staff ทั้งหมดของทริป (preload Staff)
func (r *TripStaffRepository) FindByTrip(tripID uint) ([]models.TripStaff, error) {
	var items []models.TripStaff
	err := r.db.Preload("Staff").Where("trip_id = ?", tripID).Find(&items).Error
	return items, err
}

// ลบ assignment ทั้งหมดของบทบาทที่กำหนดในทริป (เช่นลบ driver เดิมทั้งหมด)
func (r *TripStaffRepository) DeleteByTripAndRole(tripID uint, role string) error {
	return r.db.Where("trip_id = ? AND role = ?", tripID, role).Delete(&models.TripStaff{}).Error
}

// เพิ่มหลายรายการในครั้งเดียว
func (r *TripStaffRepository) CreateBulk(items []models.TripStaff) error {
	return r.db.Create(&items).Error
}

// ลบ assignment รายคน
func (r *TripStaffRepository) DeleteOne(tripID, staffID uint, role string) error {
	return r.db.Where("trip_id = ? AND staff_id = ? AND role = ?", tripID, staffID, role).
		Delete(&models.TripStaff{}).Error
}

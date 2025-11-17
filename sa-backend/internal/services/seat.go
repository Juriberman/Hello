package services

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
)

type SeatService struct {
	repo        *repositories.SeatRepository
	vehicleRepo *repositories.VehicleRepository
}

func NewSeatService(repo *repositories.SeatRepository, vehicleRepo *repositories.VehicleRepository) *SeatService {
	return &SeatService{repo: repo, vehicleRepo: vehicleRepo}
}

type CreateSeatParam struct {
	Name      string
	VehicleID uint
}
type UpdateSeatParam struct {
	Name *string
}

func (s *SeatService) CreateSeat(p CreateSeatParam) (*models.Seat, error) {
	// FK: vehicle ต้องมีจริง
	if _, err := s.vehicleRepo.GetByID(p.VehicleID); err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("vehicle not found")
		}
		return nil, err
	}
	return s.repo.Create(&models.Seat{Name: p.Name, VehicleID: p.VehicleID})
}

func (s *SeatService) GetSeats(option *dynamicquery.QueryOption) ([]*models.Seat, int, error) {
	return s.repo.GetAll(option)
}

func (s *SeatService) GetSeat(id uint) (*models.Seat, error) {
	return s.repo.GetByID(id)
}

func (s *SeatService) UpdateSeat(id uint, p UpdateSeatParam) (*models.Seat, error) {
	item, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if p.Name != nil {
		item.Name = *p.Name
	}
	return s.repo.Update(item)
}

func (s *SeatService) DeleteSeat(id uint) error {
	return s.repo.DeleteByID(id)
}

func (s *SeatService) DeleteSeats(ids []uint) (int64, error) {
	return s.repo.DeleteByIDs(ids)
}

func (s *SeatService) GetSeatsByVehicleID(vehicleID uint, option *dynamicquery.QueryOption) ([]*models.Seat, int, error) {
	return s.repo.GetAllByVehicleID(vehicleID, option)
}

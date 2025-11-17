package services

import (
	"errors"
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"

	"gorm.io/gorm"
)

var (
	ErrVehicleStatusChangeNotAllowed = errors.New("cannot change vehicle status while a trip is in progress for this vehicle")
)

type VehicleService struct {
	repo *repositories.VehicleRepository
	db   *gorm.DB
}

func NewVehicleService(db *gorm.DB, repo *repositories.VehicleRepository) *VehicleService {
	return &VehicleService{repo: repo, db: db}
}

type CreateVehicleParam struct {
	LicensePlate     string
	Model            string
	TypeID           uint
	StatusID         uint
	CurrentStationID *uint
}
type UpdateVehicleParam struct {
	LicensePlate     *string
	Model            *string
	TypeID           *uint
	StatusID         *uint
	CurrentStationID *uint
}

func (s *VehicleService) CreateVehicle(p CreateVehicleParam) (*models.Vehicle, error) {
	v, err := s.repo.Create(&models.Vehicle{
		LicensePlate:     p.LicensePlate,
		Model:            p.Model,
		TypeID:           p.TypeID,
		StatusID:         p.StatusID,
		CurrentStationID: p.CurrentStationID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create vehicle: %w", err)
	}
	return v, nil
}

func (s *VehicleService) GetVehicles(option *dynamicquery.QueryOption) ([]*models.Vehicle, int, error) {
	return s.repo.GetAll(option)
}

func (s *VehicleService) GetVehicle(id uint) (*models.Vehicle, error) {
	return s.repo.GetByID(id)
}

func (s *VehicleService) UpdateVehicle(id uint, p UpdateVehicleParam) (*models.Vehicle, error) {
	v, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if p.StatusID != nil && *p.StatusID != v.StatusID {
		var cnt int64
		if err := s.db.Model(&models.Trip{}).
			Where("vehicle_id = ? AND status = ?", id, TripStatusInProgress).
			Count(&cnt).Error; err != nil {
			return nil, err
		}
		if cnt > 0 {
			return nil, ErrVehicleStatusChangeNotAllowed
		}
	}
	if p.LicensePlate != nil {
		v.LicensePlate = *p.LicensePlate
	}
	if p.Model != nil {
		v.Model = *p.Model
	}
	if p.TypeID != nil {
		v.TypeID = *p.TypeID
	}
	if p.StatusID != nil {
		v.StatusID = *p.StatusID
	}
	if p.CurrentStationID != nil {
		v.CurrentStationID = p.CurrentStationID
	}
	return s.repo.Update(v)
}

func (s *VehicleService) DeleteVehicle(id uint) error {
	return s.repo.DeleteByID(id)
}

func (s *VehicleService) DeleteVehicles(ids []uint) (int64, error) {
	return s.repo.DeleteByIDs(ids)
}

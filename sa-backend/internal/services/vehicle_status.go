package services

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
)

type VehicleStatusService struct {
	repo *repositories.VehicleStatusRepository
}

func NewVehicleStatusService(repo *repositories.VehicleStatusRepository) *VehicleStatusService {
	return &VehicleStatusService{repo: repo}
}

type CreateVehicleStatusParam struct {
	Name string
}
type UpdateVehicleStatusParam struct {
	Name string
}

func (s *VehicleStatusService) CreateVehicleStatus(p CreateVehicleStatusParam) (*models.VehicleStatus, error) {
	vs, err := s.repo.Create(&models.VehicleStatus{Name: p.Name})
	if err != nil {
		return nil, fmt.Errorf("failed to create vehicle_status: %w", err)
	}
	return vs, nil
}

func (s *VehicleStatusService) GetVehicleStatuses(option *dynamicquery.QueryOption) ([]*models.VehicleStatus, int, error) {
	return s.repo.GetAll(option)
}

func (s *VehicleStatusService) GetVehicleStatus(id uint) (*models.VehicleStatus, error) {
	return s.repo.GetByID(id)
}

func (s *VehicleStatusService) UpdateVehicleStatus(id uint, p UpdateVehicleStatusParam) (*models.VehicleStatus, error) {
	vs, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	vs.Name = p.Name
	return s.repo.Update(vs)
}

func (s *VehicleStatusService) DeleteVehicleStatus(id uint) error {
	return s.repo.DeleteByID(id)
}

func (s *VehicleStatusService) DeleteVehicleStatuses(ids []uint) (int64, error) {
	return s.repo.DeleteByIDs(ids)
}

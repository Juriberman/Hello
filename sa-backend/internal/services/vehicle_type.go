package services

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
)

type VehicleTypeService struct {
	vehicleTypeRepo *repositories.VehicleTypeRepository
}

func NewVehicleTypeService(vehicleTypeRepo *repositories.VehicleTypeRepository) *VehicleTypeService {
	return &VehicleTypeService{
		vehicleTypeRepo: vehicleTypeRepo,
	}
}

type CreateVehicleTypeParam struct {
	Name string
}

func (s *VehicleTypeService) CreateVehicleType(param CreateVehicleTypeParam) (*models.VehicleType, error) {
	passenger, err := s.vehicleTypeRepo.Create(&models.VehicleType{
		Name: param.Name,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create vehicle_type: %w", err)
	}

	return passenger, err
}

func (s *VehicleTypeService) GetVehicleTypes(option *dynamicquery.QueryOption) ([]*models.VehicleType, int, error) {
	return s.vehicleTypeRepo.GetAll(option)
}

type UpdateVehicleTypeParam struct {
	Name string
}

func (s *VehicleTypeService) GetVehicleType(id uint) (*models.VehicleType, error) {
	return s.vehicleTypeRepo.GetByID(id)
}

func (s *VehicleTypeService) UpdateVehicleType(id uint, p UpdateVehicleTypeParam) (*models.VehicleType, error) {
	vt, err := s.vehicleTypeRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	vt.Name = p.Name
	return s.vehicleTypeRepo.Update(vt)
}

func (s *VehicleTypeService) DeleteVehicleType(id uint) error {
	return s.vehicleTypeRepo.DeleteByID(id)
}

func (s *VehicleTypeService) DeleteVehicleTypes(ids []uint) (int64, error) {
	return s.vehicleTypeRepo.DeleteByIDs(ids)
}

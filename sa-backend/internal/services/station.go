package services

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
)

type StationService struct {
	repo *repositories.StationRepository
}

func NewStationService(repo *repositories.StationRepository) *StationService {
	return &StationService{repo: repo}
}

type CreateStationParam struct {
	Name     string
	Province string
}
type UpdateStationParam struct {
	Name     *string
	Province *string
}

func (s *StationService) CreateStation(p CreateStationParam) (*models.Station, error) {
	item, err := s.repo.Create(&models.Station{
		Name:     p.Name,
		Province: p.Province,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create station: %w", err)
	}
	return item, nil
}

// สำหรับกรองตามจังหวัด (GET /stations?province=...)
func (s *StationService) GetStationsByProvince(province string, option *dynamicquery.QueryOption) ([]*models.Station, int, error) {
	return s.repo.GetAllByProvince(province, option) // NEW
}

func (s *StationService) GetStations(option *dynamicquery.QueryOption) ([]*models.Station, int, error) {
	return s.repo.GetAll(option)
}

func (s *StationService) GetStation(id uint) (*models.Station, error) {
	return s.repo.GetByID(id)
}

func (s *StationService) UpdateStation(id uint, p UpdateStationParam) (*models.Station, error) {
	item, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if p.Name != nil {
		item.Name = *p.Name
	}
	if p.Province != nil { // NEW
		item.Province = *p.Province
	}

	return s.repo.Update(item)
}

func (s *StationService) DeleteStation(id uint) error {
	return s.repo.DeleteByID(id)
}

func (s *StationService) DeleteStations(ids []uint) (int64, error) {
	return s.repo.DeleteByIDs(ids)
}

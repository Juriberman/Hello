package services

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
)

type BaggageTypeService interface {
	Create(*models.BaggageType) (*models.BaggageType, error)
	Get(id uint) (*models.BaggageType, error)
	GetAll(opt *dynamicquery.QueryOption) ([]*models.BaggageType, int, error)
	Update(id uint, values map[string]any) (*models.BaggageType, error)
	Delete(id uint) error
	DeleteMany(ids []uint) error
}

type baggageTypeService struct {
	repo *repositories.BaggageTypeRepository
}

func NewBaggageTypeService(r *repositories.BaggageTypeRepository) BaggageTypeService {
	return &baggageTypeService{repo: r}
}

func (s *baggageTypeService) Create(m *models.BaggageType) (*models.BaggageType, error) {
	out, err := s.repo.Create(m)
	if err != nil {
		return nil, fmt.Errorf("baggage_type create failed: %w", err)
	}
	return out, nil
}

func (s *baggageTypeService) Get(id uint) (*models.BaggageType, error) {
	m, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("baggage_type get(%d) failed: %w", id, err)
	}
	return m, nil
}

func (s *baggageTypeService) GetAll(opt *dynamicquery.QueryOption) ([]*models.BaggageType, int, error) {
	rows, total, err := s.repo.GetAll(opt)
	if err != nil {
		return nil, 0, fmt.Errorf("baggage_type list failed: %w", err)
	}
	return rows, total, nil
}

func (s *baggageTypeService) Update(id uint, values map[string]any) (*models.BaggageType, error) {
	m, err := s.repo.Update(id, values)
	if err != nil {
		return nil, fmt.Errorf("baggage_type update(%d) failed: %w", id, err)
	}
	return m, nil
}

func (s *baggageTypeService) Delete(id uint) error {
	if err := s.repo.DeleteByID(id); err != nil {
		return fmt.Errorf("baggage_type delete(%d) failed: %w", id, err)
	}
	return nil
}

func (s *baggageTypeService) DeleteMany(ids []uint) error {
	if err := s.repo.DeleteByIDs(ids); err != nil {
		return fmt.Errorf("baggage_type delete many %v failed: %w", ids, err)
	}
	return nil
}

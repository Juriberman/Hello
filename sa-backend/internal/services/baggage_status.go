package services

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
)

type BaggageStatusService interface {
	Create(*models.BaggageStatus) (*models.BaggageStatus, error)
	Get(id uint) (*models.BaggageStatus, error)
	GetAll(opt *dynamicquery.QueryOption) ([]*models.BaggageStatus, int, error)
	Update(id uint, values map[string]any) (*models.BaggageStatus, error)
	Delete(id uint) error
	DeleteMany(ids []uint) error
}

type baggageStatusService struct {
	repo *repositories.BaggageStatusRepository
}

func NewBaggageStatusService(r *repositories.BaggageStatusRepository) BaggageStatusService {
	return &baggageStatusService{repo: r}
}

func (s *baggageStatusService) Create(m *models.BaggageStatus) (*models.BaggageStatus, error) {
	out, err := s.repo.Create(m)
	if err != nil {
		return nil, fmt.Errorf("baggage_status create failed: %w", err)
	}
	return out, nil
}

func (s *baggageStatusService) Get(id uint) (*models.BaggageStatus, error) {
	m, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("baggage_status get(%d) failed: %w", id, err)
	}
	return m, nil
}

func (s *baggageStatusService) GetAll(opt *dynamicquery.QueryOption) ([]*models.BaggageStatus, int, error) {
	rows, total, err := s.repo.GetAll(opt)
	if err != nil {
		return nil, 0, fmt.Errorf("baggage_status list failed: %w", err)
	}
	return rows, total, nil
}

func (s *baggageStatusService) Update(id uint, values map[string]any) (*models.BaggageStatus, error) {
	m, err := s.repo.Update(id, values)
	if err != nil {
		return nil, fmt.Errorf("baggage_status update(%d) failed: %w", id, err)
	}
	return m, nil
}

func (s *baggageStatusService) Delete(id uint) error {
	if err := s.repo.DeleteByID(id); err != nil {
		return fmt.Errorf("baggage_status delete(%d) failed: %w", id, err)
	}
	return nil
}

func (s *baggageStatusService) DeleteMany(ids []uint) error {
	if err := s.repo.DeleteByIDs(ids); err != nil {
		return fmt.Errorf("baggage_status delete many %v failed: %w", ids, err)
	}
	return nil
}

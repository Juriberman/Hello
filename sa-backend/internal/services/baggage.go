package services

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
)

type BaggageService interface {
	Create(*models.Baggage) (*models.Baggage, error)
	Get(id uint) (*models.Baggage, error)
	GetAll(opt *dynamicquery.QueryOption) ([]*models.Baggage, int, error)
	Update(id uint, values map[string]any) (*models.Baggage, error)
	Delete(id uint) error
	DeleteMany(ids []uint) error
}

type baggageService struct {
	repo *repositories.BaggageRepository
}

func NewBaggageService(r *repositories.BaggageRepository) BaggageService {
	return &baggageService{repo: r}
}

func (s *baggageService) Create(m *models.Baggage) (*models.Baggage, error) {
	out, err := s.repo.Create(m)
	if err != nil {
		return nil, fmt.Errorf("baggage create failed: %w", err)
	}
	return out, nil
}

func (s *baggageService) Get(id uint) (*models.Baggage, error) {
	m, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("baggage get(%d) failed: %w", id, err)
	}
	return m, nil
}

func (s *baggageService) GetAll(opt *dynamicquery.QueryOption) ([]*models.Baggage, int, error) {
	rows, total, err := s.repo.GetAll(opt)
	if err != nil {
		return nil, 0, fmt.Errorf("baggage list failed: %w", err)
	}
	return rows, total, nil
}

func (s *baggageService) Update(id uint, values map[string]any) (*models.Baggage, error) {
	m, err := s.repo.Update(id, values)
	if err != nil {
		return nil, fmt.Errorf("baggage update(%d) failed: %w", id, err)
	}
	return m, nil
}

func (s *baggageService) Delete(id uint) error {
	if err := s.repo.DeleteByID(id); err != nil {
		return fmt.Errorf("baggage delete(%d) failed: %w", id, err)
	}
	return nil
}

func (s *baggageService) DeleteMany(ids []uint) error {
	if err := s.repo.DeleteByIDs(ids); err != nil {
		return fmt.Errorf("baggage delete many %v failed: %w", ids, err)
	}
	return nil
}

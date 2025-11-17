package services

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
)

type StaffService interface {
	Create(*models.Staff) (*models.Staff, error)
	Get(id uint) (*models.Staff, error)
	GetAll(opt *dynamicquery.QueryOption) ([]*models.Staff, int, error)
	Update(id uint, values map[string]any) (*models.Staff, error)
	Delete(id uint) error
	DeleteMany(ids []uint) error
}

type staffService struct {
	repo *repositories.StaffRepository
}

func NewStaffService(r *repositories.StaffRepository) StaffService {
	return &staffService{repo: r}
}

func (s *staffService) Create(m *models.Staff) (*models.Staff, error) {
	out, err := s.repo.Create(m)
	if err != nil {
		return nil, fmt.Errorf("staff create failed: %w", err)
	}
	return out, nil
}

func (s *staffService) Get(id uint) (*models.Staff, error) {
	m, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("staff get(%d) failed: %w", id, err)
	}
	return m, nil
}

func (s *staffService) GetAll(opt *dynamicquery.QueryOption) ([]*models.Staff, int, error) {
	rows, total, err := s.repo.GetAll(opt)
	if err != nil {
		return nil, 0, fmt.Errorf("staff list failed: %w", err)
	}
	return rows, total, nil
}

func (s *staffService) Update(id uint, values map[string]any) (*models.Staff, error) {
	m, err := s.repo.Update(id, values)
	if err != nil {
		return nil, fmt.Errorf("staff update(%d) failed: %w", id, err)
	}
	return m, nil
}

func (s *staffService) Delete(id uint) error {
	if err := s.repo.DeleteByID(id); err != nil {
		return fmt.Errorf("staff delete(%d) failed: %w", id, err)
	}
	return nil
}

func (s *staffService) DeleteMany(ids []uint) error {
	if err := s.repo.DeleteByIDs(ids); err != nil {
		return fmt.Errorf("staff delete many %v failed: %w", ids, err)
	}
	return nil
}

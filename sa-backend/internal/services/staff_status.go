package services

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
)

type StaffStatusService interface {
	Create(*models.StaffStatus) (*models.StaffStatus, error)
	Get(id uint) (*models.StaffStatus, error)
	GetAll(opt *dynamicquery.QueryOption) ([]*models.StaffStatus, int, error)
	Update(id uint, values map[string]any) (*models.StaffStatus, error)
	Delete(id uint) error
	DeleteMany(ids []uint) error
}

type staffStatusService struct {
	repo *repositories.StaffStatusRepository
}

func NewStaffStatusService(r *repositories.StaffStatusRepository) StaffStatusService {
	return &staffStatusService{repo: r}
}

func (s *staffStatusService) Create(m *models.StaffStatus) (*models.StaffStatus, error) {
	out, err := s.repo.Create(m)
	if err != nil {
		return nil, fmt.Errorf("staff_status create failed: %w", err)
	}
	return out, nil
}

func (s *staffStatusService) Get(id uint) (*models.StaffStatus, error) {
	m, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("staff_status get(%d) failed: %w", id, err)
	}
	return m, nil
}

func (s *staffStatusService) GetAll(opt *dynamicquery.QueryOption) ([]*models.StaffStatus, int, error) {
	rows, total, err := s.repo.GetAll(opt)
	if err != nil {
		return nil, 0, fmt.Errorf("staff_status list failed: %w", err)
	}
	return rows, total, nil
}

func (s *staffStatusService) Update(id uint, values map[string]any) (*models.StaffStatus, error) {
	m, err := s.repo.Update(id, values)
	if err != nil {
		return nil, fmt.Errorf("staff_status update(%d) failed: %w", id, err)
	}
	return m, nil
}

func (s *staffStatusService) Delete(id uint) error {
	if err := s.repo.DeleteByID(id); err != nil {
		return fmt.Errorf("staff_status delete(%d) failed: %w", id, err)
	}
	return nil
}

func (s *staffStatusService) DeleteMany(ids []uint) error {
	if err := s.repo.DeleteByIDs(ids); err != nil {
		return fmt.Errorf("staff_status delete many %v failed: %w", ids, err)
	}
	return nil
}

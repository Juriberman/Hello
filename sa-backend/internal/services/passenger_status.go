package services

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
)

type PassengerStatusService struct {
	repo *repositories.PassengerStatusRepository
}

func NewPassengerStatusService(repo *repositories.PassengerStatusRepository) *PassengerStatusService {
	return &PassengerStatusService{repo: repo}
}

type CreatePassengerStatusParam struct {
	Name string
}
type UpdatePassengerStatusParam struct {
	Name string
}

func (s *PassengerStatusService) CreatePassengerStatus(p CreatePassengerStatusParam) (*models.PassengerStatus, error) {
	vs, err := s.repo.Create(&models.PassengerStatus{Name: p.Name})
	if err != nil {
		return nil, fmt.Errorf("failed to create passenger_status: %w", err)
	}
	return vs, nil
}

func (s *PassengerStatusService) GetPassengerStatuses(option *dynamicquery.QueryOption) ([]*models.PassengerStatus, int, error) {
	return s.repo.GetAll(option)
}

func (s *PassengerStatusService) GetPassengerStatus(id uint) (*models.PassengerStatus, error) {
	return s.repo.GetByID(id)
}

func (s *PassengerStatusService) UpdatePassengerStatus(id uint, p UpdatePassengerStatusParam) (*models.PassengerStatus, error) {
	vs, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	vs.Name = p.Name
	return s.repo.Update(vs)
}

func (s *PassengerStatusService) DeletePassengerStatus(id uint) error {
	return s.repo.DeleteByID(id)
}

func (s *PassengerStatusService) DeletePassengerStatuses(ids []uint) (int64, error) {
	return s.repo.DeleteByIDs(ids)
}

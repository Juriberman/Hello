package services

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
)

type FeedbackStatusService struct {
	repo *repositories.FeedbackStatusRepository
}

func NewFeedbackStatusService(repo *repositories.FeedbackStatusRepository) *FeedbackStatusService {
	return &FeedbackStatusService{repo: repo}
}

type CreateFeedbackStatusParam struct {
	Name string
}
type UpdateFeedbackStatusParam struct {
	Name string
}

func (s *FeedbackStatusService) CreateFeedbackStatus(p CreateFeedbackStatusParam) (*models.FeedbackStatus, error) {
	vs, err := s.repo.Create(&models.FeedbackStatus{Name: p.Name})
	if err != nil {
		return nil, fmt.Errorf("failed to create feedback_status: %w", err)
	}
	return vs, nil
}

func (s *FeedbackStatusService) GetFeedbackStatuses(option *dynamicquery.QueryOption) ([]*models.FeedbackStatus, int, error) {
	return s.repo.GetAll(option)
}

func (s *FeedbackStatusService) GetFeedbackStatus(id uint) (*models.FeedbackStatus, error) {
	return s.repo.GetByID(id)
}

func (s *FeedbackStatusService) UpdateFeedbackStatus(id uint, p UpdateFeedbackStatusParam) (*models.FeedbackStatus, error) {
	vs, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	vs.Name = p.Name
	return s.repo.Update(vs)
}

func (s *FeedbackStatusService) DeleteFeedbackStatus(id uint) error {
	return s.repo.DeleteByID(id)
}

func (s *FeedbackStatusService) DeleteFeedbackStatuses(ids []uint) (int64, error) {
	return s.repo.DeleteByIDs(ids)
}

package services

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
)

type FeedbackTypeService struct {
	typeRepo *repositories.FeedbackTypeRepository
}

func NewFeedbackTypeService(typeRepo *repositories.FeedbackTypeRepository) *FeedbackTypeService {
	return &FeedbackTypeService{
		typeRepo: typeRepo,
	}
}

type CreateFeedbackTypeParam struct {
	Name string
}

type UpdateFeedbackTypeParam struct {
	Name *string
}

func (s *FeedbackTypeService) CreateType(p CreateFeedbackTypeParam) (*models.FeedbackType, error) {
	row := &models.FeedbackType{
		Name: p.Name,
	}
	out, err := s.typeRepo.Create(row)
	if err != nil {
		return nil, fmt.Errorf("failed to create feedback_type: %w", err)
	}
	return out, nil
}

func (s *FeedbackTypeService) GetType(id uint) (*models.FeedbackType, error) {
	return s.typeRepo.GetByID(id)
}

func (s *FeedbackTypeService) GetTypes(option *dynamicquery.QueryOption) ([]*models.FeedbackType, int, error) {
	return s.typeRepo.GetAll(option)
}

func (s *FeedbackTypeService) UpdateType(id uint, p UpdateFeedbackTypeParam) (*models.FeedbackType, error) {
	values := map[string]any{}

	if p.Name != nil {
		values["Name"] = *p.Name
	}

	if len(values) == 0 {
		return s.typeRepo.GetByID(id)
	}
	return s.typeRepo.Update(id, values)
}

func (s *FeedbackTypeService) DeleteType(id uint) error {
	return s.typeRepo.DeleteByID(id)
}

func (s *FeedbackTypeService) DeleteTypes(ids []uint) error {
	return s.typeRepo.DeleteByIDs(ids)
}

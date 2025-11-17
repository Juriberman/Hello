package services

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
)

type FeedbackService struct {
	feedbackRepo *repositories.FeedbackRepository
}

func NewFeedbackService(feedbackRepo *repositories.FeedbackRepository) *FeedbackService {
	return &FeedbackService{
		feedbackRepo: feedbackRepo,
	}
}

type CreateFeedbackParam struct {
	Name            string
	Email           string
	Phonenumber     string
	FeedbackDetails string

	BookingID        *uint
	LicensePlate     string
	FeedbackTypeName string
}

type UpdateFeedbackParam struct {
	Name            *string
	Email           *string
	Phonenumber     *string
	FeedbackDetails *string

	BookingID        *uint
	LicensePlate     *string
	FeedbackTypeName *string
	FeedbackStatusID *uint
}

func (s *FeedbackService) CreateFeedback(p CreateFeedbackParam) (*models.FeedBack, error) {
	row := &models.FeedBack{
		Name:             p.Name,
		Email:            p.Email,
		Phonenumber:      p.Phonenumber,
		FeedbackDetails:  p.FeedbackDetails,
		BookingID:        p.BookingID,
		LicensePlate:     p.LicensePlate,
		FeedbackTypeName: p.FeedbackTypeName,
	}
	out, err := s.feedbackRepo.Create(row)
	if err != nil {
		return nil, fmt.Errorf("failed to create feedback: %w", err)
	}
	return out, nil
}

func (s *FeedbackService) GetFeedback(id uint) (*models.FeedBack, error) {
	return s.feedbackRepo.GetByID(id)
}

func (s *FeedbackService) GetFeedbacks(option *dynamicquery.QueryOption) ([]*models.FeedBack, int, error) {
	return s.feedbackRepo.GetAll(option)
}

func (s *FeedbackService) UpdateFeedback(id uint, p UpdateFeedbackParam) (*models.FeedBack, error) {
	values := map[string]any{}

	if p.Name != nil {
		values["Name"] = *p.Name
	}
	if p.Email != nil {
		values["Email"] = *p.Email
	}
	if p.Phonenumber != nil {
		values["Phonenumber"] = *p.Phonenumber
	}
	if p.FeedbackDetails != nil {
		values["FeedbackDetails"] = *p.FeedbackDetails
	}

	// ฟิลด์ FK/อ้างอิง
	if p.BookingID != nil {
		values["BookingID"] = p.BookingID
	}
	if p.LicensePlate != nil {
		values["LicensePlate"] = *p.LicensePlate
	}
	if p.FeedbackTypeName != nil {
		values["FeedbackTypeName"] = *p.FeedbackTypeName
	}
	if p.FeedbackStatusID != nil {
		values["FeedbackStatusID"] = *p.FeedbackStatusID
	}

	if len(values) == 0 {
		return s.feedbackRepo.GetByID(id)
	}
	return s.feedbackRepo.Update(id, values)
}

func (s *FeedbackService) DeleteFeedback(id uint) error {
	return s.feedbackRepo.DeleteByID(id)
}

func (s *FeedbackService) DeleteFeedbacks(ids []uint) error {
	return s.feedbackRepo.DeleteByIDs(ids)
}

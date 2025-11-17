package services

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
)

type PassengerService struct {
	passengerRepo *repositories.PassengerRepository
}

func NewPassengerService(passengerRepo *repositories.PassengerRepository) *PassengerService {
	return &PassengerService{
		passengerRepo: passengerRepo,
	}
}

type CreatePassengerParam struct {
	Name      string
	Phone     string
	CitizenID string
	StatusID  uint
	UserID    uint
}

type UpdatePassengerParam struct {
	Name      string
	Phone     string
	CitizenID string
	StatusID  uint
	UserID    uint
}

func (s *PassengerService) CreatePassenger(param CreatePassengerParam) (*models.Passenger, error) {
	passenger, err := s.passengerRepo.Create(&models.Passenger{
		Name:      param.Name,
		Phone:     param.Phone,
		CitizenID: param.CitizenID,
		StatusID:  param.StatusID,
		UserID:    &param.UserID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create passenger: %w", err)
	}

	return passenger, err
}

func (s *PassengerService) GetPassenger(id uint) (*models.Passenger, error) {
	return s.passengerRepo.GetByID(id)
}

func (s *PassengerService) GetPassengers(option *dynamicquery.QueryOption) ([]*models.Passenger, int, error) {
	return s.passengerRepo.GetAll(option)
}

func (s *PassengerService) UpdatePassenger(id uint, updates UpdatePassengerParam) (*models.Passenger, error) {
	values := map[string]any{}

	if updates.Name != "" {
		values["Name"] = updates.Name
	}

	if updates.Phone != "" {
		values["Phone"] = updates.Phone
	}

	if updates.CitizenID != "" {
		values["CitizenID"] = updates.CitizenID
	}

	if updates.StatusID != 0 {
		values["StatusID"] = updates.StatusID
	}

	if updates.UserID != 0 {
		values["UserID"] = updates.UserID
	}

	return s.passengerRepo.Update(id, values)
}

func (s *PassengerService) DeletePassenger(id uint) error {
	return s.passengerRepo.DeleteByID(id)
}

func (s *PassengerService) DeletePassengers(ids []uint) error {
	return s.passengerRepo.DeleteByIDs(ids)
}

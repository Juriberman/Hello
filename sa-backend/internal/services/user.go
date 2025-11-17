package services

import (
	"errors"
	"fmt"
	"net/mail"

	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"github.com/mairuu/sa-backend/pkg/utils"
	"gorm.io/gorm"
)

type UserService struct {
	userRepo      *repositories.UserRepository
	passengerRepo *repositories.PassengerRepository
	bookingRepo   *repositories.BookingRepository
}

func NewUserService(userRepo *repositories.UserRepository,
	passengerRepo *repositories.PassengerRepository,
	bookingRepo *repositories.BookingRepository) *UserService {
	return &UserService{
		userRepo:      userRepo,
		passengerRepo: passengerRepo,
		bookingRepo:   bookingRepo,
	}
}

type CreateUserParam struct {
	Email    string
	Password string
}

type UpdateUserParam struct {
	Email    string
	Password string
}

func (s *UserService) CreateUser(param CreateUserParam) (*models.User, error) {
	if _, err := mail.ParseAddress(param.Email); err != nil {
		return nil, fmt.Errorf("invalid email: %w", err)
	}

	hashedPassword, err := utils.HashPassword(param.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user, err := s.userRepo.Create(&models.User{
		Email:        param.Email,
		PasswordHash: hashedPassword,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, err
}

func (s *UserService) GetUser(id uint) (*models.User, error) {
	return s.userRepo.GetByID(id)
}

func (s *UserService) GetUsers(option *dynamicquery.QueryOption) ([]*models.User, int, error) {
	return s.userRepo.GetAll(option)
}

func (s *UserService) UpdateUser(id uint, updates UpdateUserParam) (*models.User, error) {
	values := map[string]any{}
	if updates.Email != "" {
		if _, err := mail.ParseAddress(updates.Email); err != nil {
			return nil, fmt.Errorf("invalid email: %w", err)
		}
		values["Email"] = updates.Email
	}

	if updates.Password != "" {
		hashedPassword, err := utils.HashPassword(updates.Password)
		if err != nil {
			return nil, fmt.Errorf("failed to hash password: %w", err)
		}
		values["PasswordHash"] = hashedPassword
	}

	return s.userRepo.Update(id, values)
}

func (s *UserService) DeleteUser(id uint) error {
	return s.userRepo.DeleteByID(id)
}

func (s *UserService) DeleteUsers(ids []uint) error {
	return s.userRepo.DeleteByIDs(ids)
}

type UserProfile struct {
	Name      string `json:"name"`
	Phone     string `json:"phone"`
	Email     string `json:"email"`
	CitizenID string `json:"citizen_id"`
}

func (s *UserService) GetProfile(id uint) (*UserProfile, error) {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// trying to get passenger associated with this user
	passenger, err := s.passengerRepo.GetByUserID(id)
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		passenger = &models.Passenger{
			StatusID: 1,
		}
	}

	profile := UserProfile{
		Name:      passenger.Name,
		Phone:     passenger.Phone,
		Email:     user.Email,
		CitizenID: passenger.CitizenID,
	}

	return &profile, nil
}

type UpdateProfileParam struct {
	Name      string `json:"name"`
	Phone     string `json:"phone"`
	Email     string `json:"email"`
	CitizenID string `json:"citizen_id"`
}

func (s *UserService) UpdateProfile(id uint, updates UpdateProfileParam) (*UserProfile, error) {
	user, err := s.UpdateUser(id, UpdateUserParam{
		Email: updates.Email,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	// check if a passenger with this citizenid already exists
	existingPassenger, err := s.passengerRepo.GetByCitizenID(updates.CitizenID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("failed to check existing passenger: %w", err)
	}

	// if passenger exists and belongs to a different user, return error
	if existingPassenger != nil && existingPassenger.UserID != nil && *existingPassenger.UserID != id {
		return nil, fmt.Errorf("citizen id already associated with another user")
	}

	var passenger *models.Passenger

	// check if current user already has a passenger record
	currentPassenger, err := s.passengerRepo.GetByUserID(id)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("failed to get current passenger: %w", err)
	}

	if currentPassenger != nil {
		// update existing passenger record
		updatedPassenger, err := s.passengerRepo.Update(currentPassenger.ID, map[string]any{
			"Name":      updates.Name,
			"Phone":     updates.Phone,
			"CitizenID": updates.CitizenID,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to update passenger: %w", err)
		}
		passenger = updatedPassenger
	} else if existingPassenger != nil && existingPassenger.UserID == nil {
		// claim existing unassigned passenger record
		updatedPassenger, err := s.passengerRepo.Update(existingPassenger.ID, map[string]any{
			"Name":   updates.Name,
			"Phone":  updates.Phone,
			"UserID": &user.ID,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to claim passenger record: %w", err)
		}
		passenger = updatedPassenger
	} else {
		// create new passenger record
		passenger, err = s.passengerRepo.Create(&models.Passenger{
			Name:      updates.Name,
			Phone:     updates.Phone,
			CitizenID: updates.CitizenID,
			UserID:    &user.ID,
			// magic hahaha
			StatusID: 1,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to create passenger: %w", err)
		}
	}

	profile := &UserProfile{
		Name:      passenger.Name,
		Phone:     passenger.Phone,
		Email:     user.Email,
		CitizenID: passenger.CitizenID,
	}

	return profile, nil
}

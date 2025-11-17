package services

import (
	"fmt"
	"slices"

	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
)

type RBACService struct {
	userRepo *repositories.UserRepository
	roleRepo *repositories.RoleRepository
}

func NewRBACService(userRepo *repositories.UserRepository, roleRepo *repositories.RoleRepository) *RBACService {
	return &RBACService{
		userRepo: userRepo,
		roleRepo: roleRepo,
	}
}

func (s *RBACService) AssignRolesToUser(userID uint, roleIDs []uint) error {
	return s.userRepo.AssignRoles(userID, roleIDs)
}

func (s *RBACService) RemoveRoleFromUser(userID, roleID uint) error {
	return s.userRepo.RemoveRole(userID, roleID)
}

func (s *RBACService) CheckRoles(userID uint, roleNames []string) (bool, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return false, err
	}

	hasRole := slices.ContainsFunc(roleNames, user.HasRole)

	return hasRole, nil
}

func (s *RBACService) CheckPermission(userID uint, resource, action string) (bool, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return false, fmt.Errorf("failed to get user: %w", err)
	}

	return user.HasPermission(resource, action), nil
}

func (s *RBACService) GetUserPermissions(userID uint) ([]models.Permission, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user.GetPermissions(), nil
}

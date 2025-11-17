package services

import (
	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
)

type RoleService struct {
	roleRepo       *repositories.RoleRepository
	permissionRepo *repositories.PermissionRepository
}

func NewRoleService(roleRepo *repositories.RoleRepository, permissionRepo *repositories.PermissionRepository) *RoleService {
	return &RoleService{
		roleRepo:       roleRepo,
		permissionRepo: permissionRepo,
	}
}

type CreateRoleParam struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

func (s *RoleService) CreateRole(param CreateRoleParam) (*models.Role, error) {
	role := &models.Role{
		Name:        param.Name,
		Description: param.Description,
	}

	return s.roleRepo.Create(role)
}

func (s *RoleService) GetRole(id uint) (*models.Role, error) {
	return s.roleRepo.GetByID(id)
}

func (s *RoleService) GetRoles(option *dynamicquery.QueryOption) ([]*models.Role, int, error) {
	return s.roleRepo.GetAll(option)
}

func (s *RoleService) UpdateRole(id uint, param CreateRoleParam) (*models.Role, error) {
	values := map[string]any{
		"Name":        param.Name,
		"Description": param.Description,
	}
	return s.roleRepo.Update(id, values)
}

func (s *RoleService) DeleteRole(id uint) error {
	return s.roleRepo.Delete(id)
}

func (s *RoleService) AssignPermissions(roleID uint, permissionIDs []uint) error {
	return s.roleRepo.AssignPermissions(roleID, permissionIDs)
}

package services

import (
	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
)

type PermissionService struct {
	permissionRepo *repositories.PermissionRepository
}

func NewPermissionService(permissionRepo *repositories.PermissionRepository) *PermissionService {
	return &PermissionService{
		permissionRepo: permissionRepo,
	}
}

type CreatePermissionParam struct {
	Name        string `json:"name" binding:"required"`
	Resource    string `json:"resource" binding:"required"`
	Action      string `json:"action" binding:"required"`
	Description string `json:"description"`
}

func (s *PermissionService) CreatePermission(param CreatePermissionParam) (*models.Permission, error) {
	permission := &models.Permission{
		Name:        param.Name,
		Resource:    param.Resource,
		Action:      param.Action,
		Description: param.Description,
	}

	return s.permissionRepo.Create(permission)
}

func (s *PermissionService) GetPermission(id uint) (*models.Permission, error) {
	return s.permissionRepo.GetByID(id)
}

func (s *PermissionService) GetPermissions(option *dynamicquery.QueryOption) ([]*models.Permission, int, error) {
	return s.permissionRepo.GetAll(option)
}

package repositories

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RoleRepository struct {
	db           *gorm.DB
	queryFactory *dynamicquery.QueryFactory
}

func NewRoleRepository(db *gorm.DB, queryFactory *dynamicquery.QueryFactory) *RoleRepository {
	return &RoleRepository{
		db:           db,
		queryFactory: queryFactory,
	}
}

func (r *RoleRepository) WithTx(tx *gorm.DB) *RoleRepository {
	if tx == nil {
		return r
	}
	return &RoleRepository{
		db:           tx,
		queryFactory: r.queryFactory.WithTx(tx),
	}
}

func (r *RoleRepository) Create(role *models.Role) (*models.Role, error) {
	if err := r.db.Create(role).Error; err != nil {
		return nil, fmt.Errorf("failed to create role: %w", err)
	}
	return role, nil
}

func (r *RoleRepository) GetByID(id uint) (*models.Role, error) {
	var role models.Role
	if err := r.db.Preload("Permissions").First(&role, id).Error; err != nil {
		return nil, fmt.Errorf("failed to get role by id %d: %w", id, err)
	}
	return &role, nil
}

func (r *RoleRepository) GetByName(name string) (*models.Role, error) {
	var role models.Role
	if err := r.db.Preload("Permissions").Where("name = ?", name).First(&role).Error; err != nil {
		return nil, fmt.Errorf("failed to get role by name %s: %w", name, err)
	}
	return &role, nil
}

func (r *RoleRepository) GetAll(option *dynamicquery.QueryOption) ([]*models.Role, int, error) {
	if option == nil {
		option = &dynamicquery.QueryOption{}
	}

	var roles []*models.Role
	var total int64

	builder := r.queryFactory.ForModel(models.Role{}).
		WithFilter(option.Filter)

	countQuery, err := builder.Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count roles: %w", err)
	}
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count roles: %w", err)
	}

	dataQuery, err := builder.
		WithOrdering(option.Order).
		WithPagination(option.Pagination).
		Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get roles: %w", err)
	}
	if err := dataQuery.Preload("Permissions").Find(&roles).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get roles: %w", err)
	}

	return roles, int(total), nil
}

func (r *RoleRepository) Update(id uint, values map[string]any) (*models.Role, error) {
	var role models.Role
	res := r.db.Model(&role).Clauses(clause.Returning{}).Where("id = ?", id).Updates(values)

	if res.Error != nil {
		return nil, fmt.Errorf("failed to update role %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, fmt.Errorf("failed to update role %d: %w", id, gorm.ErrRecordNotFound)
	}

	return &role, nil
}

func (r *RoleRepository) Delete(id uint) error {
	res := r.db.Delete(&models.Role{}, id)
	if res.Error != nil {
		return fmt.Errorf("failed to delete role %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("failed to delete role %d: %w", id, gorm.ErrRecordNotFound)
	}
	return nil
}

func (r *RoleRepository) AssignPermissions(roleID uint, permissionIDs []uint) error {
	role, err := r.GetByID(roleID)
	if err != nil {
		return err
	}

	var permissions []models.Permission
	if err := r.db.Where("id IN ?", permissionIDs).Find(&permissions).Error; err != nil {
		return fmt.Errorf("failed to find permissions: %w", err)
	}

	if err := r.db.Model(role).Association("Permissions").Replace(permissions); err != nil {
		return fmt.Errorf("failed to assign permissions to role: %w", err)
	}

	return nil
}

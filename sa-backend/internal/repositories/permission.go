package repositories

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
)

type PermissionRepository struct {
	db           *gorm.DB
	queryFactory *dynamicquery.QueryFactory
}

func NewPermissionRepository(db *gorm.DB, queryFactory *dynamicquery.QueryFactory) *PermissionRepository {
	return &PermissionRepository{
		db:           db,
		queryFactory: queryFactory,
	}
}

func (r *PermissionRepository) WithTx(tx *gorm.DB) *PermissionRepository {
	if tx == nil {
		return r
	}
	return &PermissionRepository{
		db:           tx,
		queryFactory: r.queryFactory.WithTx(tx),
	}
}

func (r *PermissionRepository) Create(permission *models.Permission) (*models.Permission, error) {
	if err := r.db.Create(permission).Error; err != nil {
		return nil, fmt.Errorf("failed to create permission: %w", err)
	}
	return permission, nil
}

func (r *PermissionRepository) GetByID(id uint) (*models.Permission, error) {
	var permission models.Permission
	if err := r.db.First(&permission, id).Error; err != nil {
		return nil, fmt.Errorf("failed to get permission by id %d: %w", id, err)
	}
	return &permission, nil
}

func (r *PermissionRepository) GetAll(option *dynamicquery.QueryOption) ([]*models.Permission, int, error) {
	if option == nil {
		option = &dynamicquery.QueryOption{}
	}

	var permissions []*models.Permission
	var total int64

	builder := r.queryFactory.ForModel(models.Permission{}).
		WithFilter(option.Filter)

	countQuery, err := builder.Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count permissions: %w", err)
	}
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count permissions: %w", err)
	}

	dataQuery, err := builder.
		WithOrdering(option.Order).
		WithPagination(option.Pagination).
		Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get permissions: %w", err)
	}
	if err := dataQuery.Find(&permissions).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get permissions: %w", err)
	}

	return permissions, int(total), nil
}

func (r *PermissionRepository) GetByResourceAndAction(resource, action string) (*models.Permission, error) {
	var permission models.Permission
	if err := r.db.Where("resource = ? AND action = ?", resource, action).First(&permission).Error; err != nil {
		return nil, fmt.Errorf("failed to get permission: %w", err)
	}
	return &permission, nil
}

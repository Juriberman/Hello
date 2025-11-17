package repositories

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserRepository struct {
	db           *gorm.DB
	queryFactory *dynamicquery.QueryFactory
}

func NewUserRepository(db *gorm.DB, queryFactory *dynamicquery.QueryFactory) *UserRepository {
	return &UserRepository{
		db:           db,
		queryFactory: queryFactory,
	}
}

func (r *UserRepository) WithTx(tx *gorm.DB) *UserRepository {
	if tx == nil {
		return r
	}
	return &UserRepository{
		db:           tx,
		queryFactory: r.queryFactory.WithTx(tx),
	}
}

func (r *UserRepository) Create(user *models.User) (*models.User, error) {
	if err := r.db.Create(user).Error; err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}
	return user, nil
}

func (r *UserRepository) Exists(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&models.User{}).Where("id = ?", id).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *UserRepository) GetByID(id uint) (*models.User, error) {
	var user models.User
	if err := r.preload(r.db).First(&user, id).Error; err != nil {
		return nil, fmt.Errorf("failed to get user by id %d: %w", id, err)
	}
	return &user, nil
}

func (r *UserRepository) GetByEmail(email string) (*models.User, error) {
	var user models.User
	if err := r.preload(r.db).Where("email = ?", email).First(&user).Error; err != nil {
		return nil, fmt.Errorf("failed to get user by email %s: %w", email, err)
	}
	return &user, nil
}

func (r *UserRepository) GetAll(option *dynamicquery.QueryOption) ([]*models.User, int, error) {
	if option == nil {
		option = &dynamicquery.QueryOption{}
	}

	var users []*models.User
	var total int64

	builder := r.queryFactory.ForModel(models.User{}).
		WithFilter(option.Filter)

	countQuery, err := builder.Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count users: %w", err)
	}
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count users: %w", err)
	}

	dataQuery, err := builder.
		WithOrdering(option.Order).
		WithPagination(option.Pagination).
		Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get users: %w", err)
	}
	if err := dataQuery.Preload("Roles").Find(&users).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get users: %w", err)
	}

	return users, int(total), nil
}

func (r *UserRepository) Update(id uint, values map[string]any) (*models.User, error) {
	var user models.User
	res := r.db.Model(&user).Clauses(clause.Returning{}).Where("id = ?", id).Updates(values)

	if res.Error != nil {
		return nil, fmt.Errorf("failed to update user %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, fmt.Errorf("failed to update user %d: %w", id, gorm.ErrRecordNotFound)
	}

	// Reload with roles and permissions
	if err := r.db.Preload("Roles.Permissions").First(&user, id).Error; err != nil {
		return nil, fmt.Errorf("failed to reload user: %w", err)
	}

	return &user, nil
}

func (r *UserRepository) DeleteByID(id uint) error {
	return r.DeleteByIDs([]uint{id})
}

func (r *UserRepository) DeleteByIDs(ids []uint) error {
	res := r.db.Delete(&models.User{}, ids)

	if res.Error != nil {
		return fmt.Errorf("failed to delete users %d: %w", ids, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("failed to delete users %d: %w", ids, gorm.ErrRecordNotFound)
	}

	return nil
}

func (r *UserRepository) AssignRoles(userID uint, roleIDs []uint) error {
	user, err := r.GetByID(userID)
	if err != nil {
		return err
	}

	var roles []models.Role
	if err := r.db.Where("id IN ?", roleIDs).Find(&roles).Error; err != nil {
		return fmt.Errorf("failed to find roles: %w", err)
	}

	if err := r.db.Model(user).Association("Roles").Replace(roles); err != nil {
		return fmt.Errorf("failed to assign roles to user: %w", err)
	}

	return nil
}

func (r *UserRepository) RemoveRole(userID, roleID uint) error {
	user, err := r.GetByID(userID)
	if err != nil {
		return err
	}

	var role models.Role
	role.ID = roleID

	if err := r.db.Model(user).Association("Roles").Delete(&role); err != nil {
		return fmt.Errorf("failed to remove role from user: %w", err)
	}

	return nil
}

func (r *UserRepository) preload(q *gorm.DB) *gorm.DB {
	return q.Preload("Roles.Permissions").Preload("Passenger")
}

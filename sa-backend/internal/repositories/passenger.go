package repositories

import (
	"errors"
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PassengerRepository struct {
	db           *gorm.DB
	queryFactory *dynamicquery.QueryFactory
}

func NewPassengerRepository(db *gorm.DB, queryFactory *dynamicquery.QueryFactory) *PassengerRepository {
	return &PassengerRepository{
		db:           db,
		queryFactory: queryFactory,
	}
}

func (r *PassengerRepository) WithTx(tx *gorm.DB) *PassengerRepository {
	if tx == nil {
		return r
	}
	return &PassengerRepository{
		db:           tx,
		queryFactory: r.queryFactory.WithTx(tx),
	}
}

func (r *PassengerRepository) Create(passenger *models.Passenger) (*models.Passenger, error) {
	if err := r.db.Create(passenger).Error; err != nil {
		return nil, fmt.Errorf("failed to create passenger: %w", err)
	}
	return passenger, nil
}

func (r *PassengerRepository) GetByID(id uint) (*models.Passenger, error) {
	var passenger models.Passenger
	if err := r.preload(r.db.First(&passenger, id)).Error; err != nil {
		return nil, fmt.Errorf("failed to get passenger by id %d: %w", id, err)
	}
	return &passenger, nil
}

func (r *PassengerRepository) GetByPhone(phone string) (*models.Passenger, error) {
	var passenger models.Passenger
	if err := r.preload(r.db.Where("phone = ?", phone).First(&passenger)).Error; err != nil {
		return nil, fmt.Errorf("failed to get passenger by phone  %s: %w", phone, err)
	}
	return &passenger, nil
}

func (r *PassengerRepository) GetByUserID(userID uint) (*models.Passenger, error) {
	var passenger models.Passenger
	if err := r.preload(r.db.Where("user_id = ?", userID)).First(&passenger).Error; err != nil {
		return nil, fmt.Errorf("failed to get passenger by user id %d: %w", userID, err)
	}
	return &passenger, nil
}

func (r *PassengerRepository) GetByCitizenID(citizenID string) (*models.Passenger, error) {
	var passenger models.Passenger
	if err := r.preload(r.db.Where("citizen_id = ?", citizenID)).First(&passenger).Error; err != nil {
		return nil, fmt.Errorf("failed to get passenger by email %s: %w", citizenID, err)
	}
	return &passenger, nil
}

func (r *PassengerRepository) GetAll(option *dynamicquery.QueryOption) ([]*models.Passenger, int, error) {
	if option == nil {
		option = &dynamicquery.QueryOption{}
	}

	var passengers []*models.Passenger
	var total int64

	builder := r.queryFactory.ForModel(models.Passenger{}).
		WithFilter(option.Filter)

	countQuery, err := builder.Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count passengers: %w", err)
	}
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count passengers: %w", err)
	}

	dataQuery, err := builder.
		WithOrdering(option.Order).
		WithPagination(option.Pagination).
		Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get passengers: %w", err)
	}
	if err := r.preload(dataQuery).Find(&passengers).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get passengers: %w", err)
	}

	return passengers, int(total), nil
}

func (r *PassengerRepository) Update(id uint, values map[string]any) (*models.Passenger, error) {
	var passenger models.Passenger
	res := r.db.Model(&passenger).Clauses(clause.Returning{}).Where("id = ?", id).Updates(values)

	if res.Error != nil {
		return nil, fmt.Errorf("failed to update passenger %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, fmt.Errorf("failed to update passenger %d: %w", id, gorm.ErrRecordNotFound)
	}

	return &passenger, nil
}

func (r *PassengerRepository) UpsertByCitizenID(p *models.Passenger) (*models.Passenger, error) {
	existing, err := r.GetByCitizenID(p.CitizenID)
	if err == nil {
		return r.Update(existing.ID, map[string]any{
			"Name":  p.Name,
			"Phone": p.Phone,
		})
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return r.Create(p)
	}
	return nil, err
}

func (r *PassengerRepository) DeleteByID(id uint) error {
	return r.DeleteByIDs([]uint{id})
}

func (r *PassengerRepository) DeleteByIDs(ids []uint) error {
	res := r.db.Delete(&models.Passenger{}, ids)

	if res.Error != nil {
		return fmt.Errorf("failed to delete passengers %v: %w", ids, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("failed to delete passengers %v: %w", ids, gorm.ErrRecordNotFound)
	}

	return nil
}

func (r *PassengerRepository) preload(q *gorm.DB) *gorm.DB {
	return q.Preload("User").Preload("Status")
}

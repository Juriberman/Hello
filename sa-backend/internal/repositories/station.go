package repositories

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
)

type StationRepository struct {
	db           *gorm.DB
	queryFactory *dynamicquery.QueryFactory
}

func NewStationRepository(db *gorm.DB, qf *dynamicquery.QueryFactory) *StationRepository {
	return &StationRepository{db: db, queryFactory: qf}
}

func (r *StationRepository) WithTx(tx *gorm.DB) *StationRepository {
	if tx == nil {
		return r
	}
	return &StationRepository{
		db:           tx,
		queryFactory: r.queryFactory.WithTx(tx),
	}
}

func (r *StationRepository) Create(s *models.Station) (*models.Station, error) {
	if err := r.db.Create(s).Error; err != nil {
		return nil, fmt.Errorf("failed to create station: %w", err)
	}
	return s, nil
}

func (r *StationRepository) GetAll(option *dynamicquery.QueryOption) ([]*models.Station, int, error) {
	if option == nil {
		option = &dynamicquery.QueryOption{}
	}
	var items []*models.Station
	var total int64

	builder := r.queryFactory.ForModel(models.Station{}).WithFilter(option.Filter)

	countQuery, err := builder.Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build count query: %w", err)
	}
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count stations: %w", err)
	}

	dataQuery, err := builder.WithOrdering(option.Order).WithPagination(option.Pagination).Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build data query: %w", err)
	}
	if err := dataQuery.Find(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get stations: %w", err)
	}

	return items, int(total), nil
}

func (r *StationRepository) GetByID(id uint) (*models.Station, error) {
	var s models.Station
	if err := r.db.First(&s, id).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *StationRepository) Update(s *models.Station) (*models.Station, error) {
	if err := r.db.Save(s).Error; err != nil {
		return nil, fmt.Errorf("failed to update station: %w", err)
	}
	return s, nil
}

func (r *StationRepository) DeleteByID(id uint) error {
	if err := r.db.Delete(&models.Station{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete station: %w", err)
	}
	return nil
}

func (r *StationRepository) DeleteByIDs(ids []uint) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	tx := r.db.Delete(&models.Station{}, ids) // WHERE id IN (...)
	if tx.Error != nil {
		return 0, fmt.Errorf("failed to delete stations: %w", tx.Error)
	}
	return tx.RowsAffected, nil
}

// ดึงสถานีตามจังหวัด
func (r *StationRepository) GetAllByProvince(province string, option *dynamicquery.QueryOption) ([]*models.Station, int, error) {
	if option == nil {
		option = &dynamicquery.QueryOption{}
	}

	var items []*models.Station
	var total int64
	builder := r.queryFactory.ForModel(models.Station{}).WithFilter(option.Filter)

	countQuery, err := builder.Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build count query: %w", err)
	}
	if err := countQuery.Where("province = ?", province).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count stations: %w", err)
	}

	dataQuery, err := builder.WithOrdering(option.Order).WithPagination(option.Pagination).Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build data query: %w", err)
	}
	if err := dataQuery.Where("province = ?", province).Find(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get stations: %w", err)
	}

	return items, int(total), nil
}

package repositories

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
)

type RouteRepository struct {
	db           *gorm.DB
	queryFactory *dynamicquery.QueryFactory
}

func NewRouteRepository(db *gorm.DB, qf *dynamicquery.QueryFactory) *RouteRepository {
	return &RouteRepository{db: db, queryFactory: qf}
}

func (r *RouteRepository) WithTx(tx *gorm.DB) *RouteRepository {
	if tx == nil {
		return r
	}
	return &RouteRepository{
		db:           tx,
		queryFactory: r.queryFactory.WithTx(tx),
	}
}

func (r *RouteRepository) Create(rt *models.Route) (*models.Route, error) {
	if err := r.db.Create(rt).Error; err != nil {
		return nil, fmt.Errorf("failed to create route: %w", err)
	}
	// โหลด relations ให้ response กลับไปครบ
	var out models.Route
	if err := r.db.Preload("Origin").Preload("Destination").First(&out, rt.ID).Error; err != nil {
		return nil, fmt.Errorf("created but failed to load relations: %w", err)
	}
	return &out, nil
}

func (r *RouteRepository) GetAll(option *dynamicquery.QueryOption) ([]*models.Route, int, error) {
	if option == nil {
		option = &dynamicquery.QueryOption{}
	}
	var items []*models.Route
	var total int64

	builder := r.queryFactory.ForModel(models.Route{}).WithFilter(option.Filter)

	countQuery, err := builder.Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build count query: %w", err)
	}
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count routes: %w", err)
	}

	dataQuery, err := builder.WithOrdering(option.Order).WithPagination(option.Pagination).Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build data query: %w", err)
	}
	dataQuery = dataQuery.Preload("Origin").Preload("Destination")
	if err := dataQuery.Find(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get routes: %w", err)
	}
	return items, int(total), nil
}

func (r *RouteRepository) GetByID(id uint) (*models.Route, error) {
	var item models.Route
	if err := r.db.Preload("Origin").Preload("Destination").First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *RouteRepository) Update(rt *models.Route) (*models.Route, error) {
	tx := r.db.Model(&models.Route{}).
		Where("id = ?", rt.ID).
		Updates(map[string]any{
			"origin_id":      rt.OriginID,
			"destination_id": rt.DestinationID,
			"distance_km":    rt.DistanceKM,
			"duration_hours": rt.DurationHours,
		})
	if tx.Error != nil {
		return nil, fmt.Errorf("failed to update route: %w", tx.Error)
	}

	var out models.Route
	if err := r.db.Preload("Origin").Preload("Destination").First(&out, rt.ID).Error; err != nil {
		return nil, fmt.Errorf("updated but failed to load relations: %w", err)
	}
	return &out, nil
}

func (r *RouteRepository) DeleteByID(id uint) error {
	if err := r.db.Delete(&models.Route{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete route: %w", err)
	}
	return nil
}

func (r *RouteRepository) DeleteByIDs(ids []uint) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	tx := r.db.Delete(&models.Route{}, ids)
	if tx.Error != nil {
		return 0, fmt.Errorf("failed to delete routes: %w", tx.Error)
	}
	return tx.RowsAffected, nil
}

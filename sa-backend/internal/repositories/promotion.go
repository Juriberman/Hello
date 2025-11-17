package repositories

import (
	"fmt"
	"time"

	"github.com/mairuu/sa-backend/internal/models"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
)

type PromotionRepository struct {
	db           *gorm.DB
	queryFactory *dynamicquery.QueryFactory
}

func NewPromotionRepository(db *gorm.DB, qf *dynamicquery.QueryFactory) *PromotionRepository {
	return &PromotionRepository{db: db, queryFactory: qf}
}

func (r *PromotionRepository) WithTx(tx *gorm.DB) *PromotionRepository {
	if tx == nil {
		return r
	}
	return &PromotionRepository{
		db:           tx,
		queryFactory: r.queryFactory.WithTx(tx),
	}
}

func (r *PromotionRepository) Create(p *models.Promotion) (*models.Promotion, error) {
	if err := r.db.Create(p).Error; err != nil {
		return nil, fmt.Errorf("failed to create promotion: %w", err)
	}
	var out models.Promotion
	if err := r.db.First(&out, p.ID).Error; err != nil {
		return nil, fmt.Errorf("created but failed to reload: %w", err)
	}
	return &out, nil
}

func (r *PromotionRepository) GetAll(option *dynamicquery.QueryOption) ([]*models.Promotion, int, error) {
	if option == nil {
		option = &dynamicquery.QueryOption{}
	}
	var items []*models.Promotion
	var total int64

	builder := r.queryFactory.
		ForModel(models.Promotion{}).
		WithFilter(option.Filter)

	countQuery, err := builder.Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build count query: %w", err)
	}
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count promotions: %w", err)
	}

	dataQuery, err := builder.
		WithOrdering(option.Order).
		WithPagination(option.Pagination).
		Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build data query: %w", err)
	}

	if err := dataQuery.Find(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get promotions: %w", err)
	}
	return items, int(total), nil
}

func (r *PromotionRepository) GetByID(id uint) (*models.Promotion, error) {
	var item models.Promotion
	if err := r.db.First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *PromotionRepository) GetByCode(code string) (*models.Promotion, error) {
	var item models.Promotion
	if err := r.db.
		Where("promotion_code = ?", code).
		First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *PromotionRepository) GetActiveByCode(code string, at time.Time) (*models.Promotion, error) {
	var item models.Promotion
	tx := r.db.
		Where("promotion_code = ? AND is_active = ?", code, true).
		Where("(starts_at IS NULL OR starts_at <= ?)", at).
		Where("(ends_at   IS NULL OR ends_at   >= ?)", at).
		First(&item)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return &item, nil
}

func (r *PromotionRepository) Update(p *models.Promotion) (*models.Promotion, error) {
	tx := r.db.Model(&models.Promotion{}).
		Where("id = ?", p.ID).
		Updates(map[string]any{
			"name":           p.Name,
			"promotion_code": p.PromotionCode,
			"description":    p.Description,
			"discount_type":  p.DiscountType,
			"discount_value": p.DiscountValue,
			"usage_limit":    p.UsageLimit,
			"starts_at":      p.StartsAt,
			"ends_at":        p.EndsAt,
			"is_active":      p.IsActive,
		})
	if tx.Error != nil {
		return nil, fmt.Errorf("failed to update promotion: %w", tx.Error)
	}
	var out models.Promotion
	if err := r.db.First(&out, p.ID).Error; err != nil {
		return nil, fmt.Errorf("updated but failed to reload: %w", err)
	}
	return &out, nil
}

func (r *PromotionRepository) ExistsByCode(code string) (bool, error) {
	var n int64
	if err := r.db.Model(&models.Promotion{}).
		Where("promotion_code = ?", code).
		Count(&n).Error; err != nil {
		return false, err
	}
	return n > 0, nil
}

func (r *PromotionRepository) DeleteByID(id uint) error {
	if err := r.db.Delete(&models.Promotion{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete promotion: %w", err)
	}
	return nil
}

func (r *PromotionRepository) DeleteByIDs(ids []uint) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	tx := r.db.Delete(&models.Promotion{}, ids)
	if tx.Error != nil {
		return 0, fmt.Errorf("failed to delete promotions: %w", tx.Error)
	}
	return tx.RowsAffected, nil
}

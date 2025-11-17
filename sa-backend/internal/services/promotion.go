package services

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
)

type PromotionService struct {
	repo *repositories.PromotionRepository
}

func NewPromotionService(r *repositories.PromotionRepository) *PromotionService {
	return &PromotionService{repo: r}
}

type CreatePromotionInput struct {
	Name          string              `json:"name" binding:"required"`
	PromotionCode string              `json:"promotion_code" binding:"required"`
	Description   string              `json:"description"`
	DiscountType  models.DiscountType `json:"discount_type" binding:"required"`
	DiscountValue float64             `json:"discount_value" binding:"required"`
	UsageLimit    *int                `json:"usage_limit"`
	StartsAt      *time.Time          `json:"starts_at"`
	EndsAt        *time.Time          `json:"ends_at"`
	IsActive      *bool               `json:"is_active"`
}

type UpdatePromotionInput struct {
	Name          *string              `json:"name"`
	PromotionCode *string              `json:"promotion_code"`
	Description   *string              `json:"description"`
	DiscountType  *models.DiscountType `json:"discount_type"`
	DiscountValue *float64             `json:"discount_value"`
	UsageLimit    *int                 `json:"usage_limit"`
	StartsAt      *time.Time           `json:"starts_at"`
	EndsAt        *time.Time           `json:"ends_at"`
	IsActive      *bool                `json:"is_active"`
}

func normalizeType(t models.DiscountType) models.DiscountType {
	switch strings.ToLower(string(t)) {
	case string(models.DiscountFixed):
		return models.DiscountFixed
	case string(models.DiscountPercent):
		return models.DiscountPercent
	default:
		return t
	}
}

func validateDiscount(t models.DiscountType, v float64) error {
	switch t {
	case models.DiscountFixed:
		if v <= 0 {
			return errors.New("discount_value must be > 0 for fixed")
		}
	case models.DiscountPercent:
		if v <= 0 || v > 100 {
			return errors.New("discount_value must be in (0, 100] for percent")
		}
	default:
		return fmt.Errorf("unsupported discount_type: %s", t)
	}
	return nil
}

func validateWindow(starts, ends *time.Time) error {
	if starts != nil && ends != nil && ends.Before(*starts) {
		return errors.New("ends_at must be after or equal to starts_at")
	}
	return nil
}

func activeByWindow(starts, ends *time.Time, now time.Time) bool {
	n := now.UTC()
	if starts != nil && n.Before(starts.UTC()) {
		return false
	}
	if ends != nil && n.After(ends.UTC()) {
		return false
	}
	return true
}

func (s *PromotionService) CreatePromotion(in CreatePromotionInput) (*models.Promotion, error) {
	dt := normalizeType(in.DiscountType)
	if err := validateDiscount(dt, in.DiscountValue); err != nil {
		return nil, err
	}
	if err := validateWindow(in.StartsAt, in.EndsAt); err != nil {
		return nil, err
	}

	exists, err := s.repo.ExistsByCode(in.PromotionCode)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("promotion_code %q already exists", in.PromotionCode)
	}

	m := &models.Promotion{
		Name:          in.Name,
		PromotionCode: in.PromotionCode,
		Description:   in.Description,
		DiscountType:  dt,
		DiscountValue: in.DiscountValue,
		UsageLimit:    in.UsageLimit,
		StartsAt:      in.StartsAt,
		EndsAt:        in.EndsAt,
		IsActive:      activeByWindow(in.StartsAt, in.EndsAt, time.Now()),
	}

	return s.repo.Create(m)
}

func (s *PromotionService) GetPromotion(id uint) (*models.Promotion, error) {
	item, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	item.IsActive = activeByWindow(item.StartsAt, item.EndsAt, time.Now())
	return item, nil
}

func (s *PromotionService) GetPromotions(opt *dynamicquery.QueryOption) ([]*models.Promotion, int, error) {
	items, total, err := s.repo.GetAll(opt)
	if err != nil {
		return nil, 0, err
	}
	now := time.Now()
	for _, it := range items {
		it.IsActive = activeByWindow(it.StartsAt, it.EndsAt, now)
	}
	return items, total, nil
}

func (s *PromotionService) UpdatePromotion(id uint, p UpdatePromotionInput) (*models.Promotion, error) {
	item, err := s.repo.GetByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, err
		}
		return nil, fmt.Errorf("get promotion: %w", err)
	}

	if p.Name != nil {
		item.Name = *p.Name
	}
	if p.PromotionCode != nil {
		item.PromotionCode = *p.PromotionCode
	}
	if p.Description != nil {
		item.Description = *p.Description
	}
	if p.DiscountType != nil {
		item.DiscountType = *p.DiscountType
	}
	if p.DiscountValue != nil {
		item.DiscountValue = *p.DiscountValue
	}
	if p.UsageLimit != nil {
		item.UsageLimit = p.UsageLimit
	}
	if p.StartsAt != nil {
		item.StartsAt = p.StartsAt
	}
	if p.EndsAt != nil {
		item.EndsAt = p.EndsAt
	}

	item.IsActive = activeByWindow(item.StartsAt, item.EndsAt, time.Now())
	return s.repo.Update(item)
}

func (s *PromotionService) DeletePromotion(id uint) error {
	return s.repo.DeleteByID(id)
}

func (s *PromotionService) DeletePromotions(ids []uint) (int64, error) {
	return s.repo.DeleteByIDs(ids)
}

func calcDiscountAmount(p *models.Promotion, subtotal float64) float64 {
	if subtotal <= 0 {
		return 0
	}
	var d float64
	switch p.DiscountType {
	case models.DiscountFixed:
		d = p.DiscountValue
	case models.DiscountPercent:
		d = subtotal * (p.DiscountValue / 100.0)
	default:
		d = 0
	}
	if d < 0 {
		d = 0
	}
	if d > subtotal {
		d = subtotal
	}
	return d
}

func (s *PromotionService) ValidateAndComputeDiscount(code string, subtotal float64, at time.Time) (float64, *models.Promotion, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return 0, nil, errors.New("promotion code is required")
	}
	if subtotal <= 0 {
		return 0, nil, errors.New("subtotal must be greater than 0")
	}

	p, err := s.repo.GetActiveByCode(code, at)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return 0, nil, fmt.Errorf("promotion code %q is invalid or inactive", code)
		}
		return 0, nil, fmt.Errorf("get promotion by code: %w", err)
	}

	if p.UsageLimit != nil && *p.UsageLimit > 0 {
		if p.UseCount >= *p.UsageLimit {
			return 0, nil, errors.New("promotion usage limit reached")
		}
	}

	discount := calcDiscountAmount(p, subtotal)
	return discount, p, nil
}

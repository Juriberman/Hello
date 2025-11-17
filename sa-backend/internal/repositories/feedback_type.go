package repositories

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type FeedbackTypeRepository struct {
	db           *gorm.DB
	queryFactory *dynamicquery.QueryFactory
}

func NewFeedbackTypeRepository(db *gorm.DB, queryFactory *dynamicquery.QueryFactory) *FeedbackTypeRepository {
	return &FeedbackTypeRepository{
		db:           db,
		queryFactory: queryFactory,
	}
}

func (r *FeedbackTypeRepository) WithTx(tx *gorm.DB) *FeedbackTypeRepository {
	if tx == nil {
		return r
	}
	return &FeedbackTypeRepository{
		db:           tx,
		queryFactory: r.queryFactory.WithTx(tx),
	}
}

func (r *FeedbackTypeRepository) Create(feedbackType *models.FeedbackType) (*models.FeedbackType, error) {
	if err := r.db.Create(feedbackType).Error; err != nil {
		return nil, fmt.Errorf("failed to create feedback_type: %w", err)
	}
	return feedbackType, nil
}

func (r *FeedbackTypeRepository) GetByID(id uint) (*models.FeedbackType, error) {
	var feedbackType models.FeedbackType
	if err := r.db.First(&feedbackType, id).Error; err != nil {
		return nil, fmt.Errorf("failed to get feedback_type by id %d: %w", id, err)
	}
	return &feedbackType, nil
}

func (r *FeedbackTypeRepository) GetAll(option *dynamicquery.QueryOption) ([]*models.FeedbackType, int, error) {
	if option == nil {
		option = &dynamicquery.QueryOption{}
	}

	var feedbackTypes []*models.FeedbackType
	var total int64

	builder := r.queryFactory.ForModel(models.FeedbackType{}).
		WithFilter(option.Filter)

	countQuery, err := builder.Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count feedback_types: %w", err)
	}
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count feedback_types: %w", err)
	}

	dataQuery, err := builder.
		WithOrdering(option.Order).
		WithPagination(option.Pagination).
		Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get feedback_types: %w", err)
	}
	if err := dataQuery.Find(&feedbackTypes).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get feedback_types: %w", err)
	}

	return feedbackTypes, int(total), nil
}

func (r *FeedbackTypeRepository) Update(id uint, values map[string]any) (*models.FeedbackType, error) {
	var feedbackType models.FeedbackType
	res := r.db.Model(&feedbackType).Clauses(clause.Returning{}).Where("id = ?", id).Updates(values)

	if res.Error != nil {
		return nil, fmt.Errorf("failed to update feedback_types %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, fmt.Errorf("failed to update feedback_types %d: %w", id, gorm.ErrRecordNotFound)
	}

	return &feedbackType, nil
}

func (r *FeedbackTypeRepository) DeleteByID(id uint) error {
	return r.DeleteByIDs([]uint{id})
}

func (r *FeedbackTypeRepository) DeleteByIDs(ids []uint) error {
	res := r.db.Delete(&models.FeedbackType{}, ids)

	if res.Error != nil {
		return fmt.Errorf("failed to delete feedback_types %v: %w", ids, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("failed to delete feedback_types %v: %w", ids, gorm.ErrRecordNotFound)
	}

	return nil
}

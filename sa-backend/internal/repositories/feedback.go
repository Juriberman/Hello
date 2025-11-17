package repositories

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type FeedbackRepository struct {
	db           *gorm.DB
	queryFactory *dynamicquery.QueryFactory
}

func NewFeedbackRepository(db *gorm.DB, queryFactory *dynamicquery.QueryFactory) *FeedbackRepository {
	return &FeedbackRepository{
		db:           db,
		queryFactory: queryFactory,
	}
}

func (r *FeedbackRepository) WithTx(tx *gorm.DB) *FeedbackRepository {
	if tx == nil {
		return r
	}
	return &FeedbackRepository{
		db:           tx,
		queryFactory: r.queryFactory.WithTx(tx),
	}
}

func (r *FeedbackRepository) Create(feedback *models.FeedBack) (*models.FeedBack, error) {
	if err := r.db.Create(feedback).Error; err != nil {
		return nil, fmt.Errorf("failed to create feedback: %w", err)
	}
	return feedback, nil
}

func (r *FeedbackRepository) GetByID(id uint) (*models.FeedBack, error) {
	var feedback models.FeedBack
	if err := r.db.First(&feedback, id).Error; err != nil {
		return nil, fmt.Errorf("failed to get feedback by id %d: %w", id, err)
	}
	return &feedback, nil
}

func (r *FeedbackRepository) GetAll(option *dynamicquery.QueryOption) ([]*models.FeedBack, int, error) {
	if option == nil {
		option = &dynamicquery.QueryOption{}
	}

	var feedbacks []*models.FeedBack
	var total int64

	builder := r.queryFactory.ForModel(models.FeedBack{}).
		WithFilter(option.Filter)

	countQuery, err := builder.Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count feedback: %w", err)
	}
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count feedback: %w", err)
	}

	dataQuery, err := builder.
		WithOrdering(option.Order).
		WithPagination(option.Pagination).
		Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get feedback: %w", err)
	}
	if err := dataQuery.Find(&feedbacks).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get feedback: %w", err)
	}

	return feedbacks, int(total), nil
}

func (r *FeedbackRepository) Update(id uint, values map[string]any) (*models.FeedBack, error) {
	var feedback models.FeedBack
	res := r.db.Model(&feedback).Clauses(clause.Returning{}).Where("id = ?", id).Updates(values)

	if res.Error != nil {
		return nil, fmt.Errorf("failed to update feedback %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, fmt.Errorf("failed to update feedback %d: %w", id, gorm.ErrRecordNotFound)
	}

	return &feedback, nil
}

func (r *FeedbackRepository) DeleteByID(id uint) error {
	return r.DeleteByIDs([]uint{id})
}

func (r *FeedbackRepository) DeleteByIDs(ids []uint) error {
	res := r.db.Delete(&models.FeedBack{}, ids)

	if res.Error != nil {
		return fmt.Errorf("failed to delete feedback %v: %w", ids, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("failed to delete feedback %v: %w", ids, gorm.ErrRecordNotFound)
	}

	return nil
}

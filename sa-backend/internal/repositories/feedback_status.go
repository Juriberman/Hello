package repositories

import (
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
)

type FeedbackStatusRepository struct {
	db           *gorm.DB
	queryFactory *dynamicquery.QueryFactory
}

func NewFeedbackStatusRepository(db *gorm.DB, qf *dynamicquery.QueryFactory) *FeedbackStatusRepository {
	return &FeedbackStatusRepository{db: db, queryFactory: qf}
}

func (r *FeedbackStatusRepository) WithTx(tx *gorm.DB) *FeedbackStatusRepository {
	if tx == nil {
		return r
	}
	return &FeedbackStatusRepository{
		db:           tx,
		queryFactory: r.queryFactory.WithTx(tx),
	}
}

func (r *FeedbackStatusRepository) Create(vs *models.FeedbackStatus) (*models.FeedbackStatus, error) {
	if err := r.db.Create(vs).Error; err != nil {
		return nil, fmt.Errorf("failed to create feedback_status: %w", err)
	}
	return vs, nil
}

func (r *FeedbackStatusRepository) GetAll(option *dynamicquery.QueryOption) ([]*models.FeedbackStatus, int, error) {
	if option == nil {
		option = &dynamicquery.QueryOption{}
	}

	var items []*models.FeedbackStatus
	var total int64

	builder := r.queryFactory.ForModel(models.FeedbackStatus{}).WithFilter(option.Filter)

	countQuery, err := builder.Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build count query: %w", err)
	}
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count feedback_statuses: %w", err)
	}

	dataQuery, err := builder.WithOrdering(option.Order).WithPagination(option.Pagination).Build()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build data query: %w", err)
	}
	if err := dataQuery.Find(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get feedback_statuses: %w", err)
	}

	return items, int(total), nil
}

func (r *FeedbackStatusRepository) GetByID(id uint) (*models.FeedbackStatus, error) {
	var item models.FeedbackStatus
	if err := r.db.First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *FeedbackStatusRepository) Update(vs *models.FeedbackStatus) (*models.FeedbackStatus, error) {
	if err := r.db.Save(vs).Error; err != nil {
		return nil, fmt.Errorf("failed to update feedback_status: %w", err)
	}
	return vs, nil
}

func (r *FeedbackStatusRepository) DeleteByID(id uint) error {
	if err := r.db.Delete(&models.FeedbackStatus{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete feedback_status: %w", err)
	}
	return nil
}

func (r *FeedbackStatusRepository) DeleteByIDs(ids []uint) (int64, error) {
	tx := r.db.Delete(&models.FeedbackStatus{}, ids)
	if tx.Error != nil {
		return 0, fmt.Errorf("failed to delete feedback_statuses: %w", tx.Error)
	}
	return tx.RowsAffected, nil
}

package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"ganapatih-url-shortener-backend/internal/models"
)

type URLRepository interface {
	GetByHash(ctx context.Context, hash string) (*models.URLMapping, error)
	GetByToken(ctx context.Context, token string) (*models.URLMapping, error)
	Create(ctx context.Context, m *models.URLMapping) error
	CreateClick(ctx context.Context, c *models.URLClick) error
	CountClicks(ctx context.Context, mappingID uuid.UUID) (int64, time.Time, error)
}

type urlRepository struct{ db *gorm.DB }

func NewURLRepository(db *gorm.DB) URLRepository { return &urlRepository{db: db} }

func (r *urlRepository) GetByHash(ctx context.Context, hash string) (*models.URLMapping, error) {
	var m models.URLMapping
	if err := r.db.WithContext(ctx).Where("url_hash = ?", hash).First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *urlRepository) GetByToken(ctx context.Context, token string) (*models.URLMapping, error) {
	var m models.URLMapping
	if err := r.db.WithContext(ctx).Where("token = ?", token).First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *urlRepository) Create(ctx context.Context, m *models.URLMapping) error {
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *urlRepository) CreateClick(ctx context.Context, c *models.URLClick) error {
	return r.db.WithContext(ctx).Create(c).Error
}

func (r *urlRepository) CountClicks(ctx context.Context, mappingID uuid.UUID) (int64, time.Time, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&models.URLClick{}).Where("mapping_id = ?", mappingID).Count(&count).Error; err != nil {
		return 0, time.Time{}, err
	}
	var last models.URLClick
	err := r.db.WithContext(ctx).Where("mapping_id = ?", mappingID).Order("clicked_at DESC").First(&last).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return count, time.Time{}, nil
	}
	if err != nil {
		return 0, time.Time{}, err
	}
	return count, last.ClickedAt, nil
}

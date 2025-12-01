package repository

import (
	"context"
	"time"

	"github.com/agentOS/services/usage/internal/models"
	"gorm.io/gorm"
)

// UsageRepository defines the interface for usage data operations.
type UsageRepository interface {
	CreateUsageRecord(ctx context.Context, record *models.UsageRecord) error
	GetUsageRecords(ctx context.Context, orgID string, start, end time.Time) ([]models.UsageRecord, error)
}

type postgresRepository struct {
	db *gorm.DB
}

// NewPostgresRepository creates a new instance of UsageRepository.
func NewPostgresRepository(db *gorm.DB) UsageRepository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) CreateUsageRecord(ctx context.Context, record *models.UsageRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

func (r *postgresRepository) GetUsageRecords(ctx context.Context, orgID string, start, end time.Time) ([]models.UsageRecord, error) {
	var records []models.UsageRecord
	err := r.db.WithContext(ctx).
		Where("organization_id = ?", orgID).
		Where("timestamp BETWEEN ? AND ?", start, end).
		Find(&records).Error
	return records, err
}

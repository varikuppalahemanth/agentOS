package repository

import (
	"context"

	"github.com/agentOS/services/marketplace/internal/models"
	"gorm.io/gorm"
)

// MarketplaceRepository defines the interface for marketplace data operations.
type MarketplaceRepository interface {
	CreateLicense(ctx context.Context, license *models.License) error
}

type postgresRepository struct {
	db *gorm.DB
}

// NewPostgresRepository creates a new instance of MarketplaceRepository.
func NewPostgresRepository(db *gorm.DB) MarketplaceRepository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) CreateLicense(ctx context.Context, license *models.License) error {
	return r.db.WithContext(ctx).Create(license).Error
}

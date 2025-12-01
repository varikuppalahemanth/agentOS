package repository

import (
	"context"

	"github.com/agentOS/services/users/internal/models"
	"gorm.io/gorm"
)

// UsersRepository defines the interface for user and organization data operations.
type UsersRepository interface {
	GetUserByID(ctx context.Context, id string) (*models.User, error)
	CreateOrganization(ctx context.Context, org *models.Organization) error
	GetOrganizationByID(ctx context.Context, id string) (*models.Organization, error)
	UpdateUserOrganization(ctx context.Context, userID, orgID string) error
}

type postgresRepository struct {
	db *gorm.DB
}

// NewPostgresRepository creates a new instance of UsersRepository.
func NewPostgresRepository(db *gorm.DB) UsersRepository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	var user models.User
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *postgresRepository) CreateOrganization(ctx context.Context, org *models.Organization) error {
	return r.db.WithContext(ctx).Create(org).Error
}

func (r *postgresRepository) GetOrganizationByID(ctx context.Context, id string) (*models.Organization, error) {
	var org models.Organization
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&org).Error; err != nil {
		return nil, err
	}
	return &org, nil
}

func (r *postgresRepository) UpdateUserOrganization(ctx context.Context, userID, orgID string) error {
	return r.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", userID).Update("organization_id", orgID).Error
}

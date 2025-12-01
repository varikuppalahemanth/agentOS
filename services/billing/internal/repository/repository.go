package repository

import (
	"context"

	"github.com/agentOS/services/billing/internal/models"
	"gorm.io/gorm"
)

// BillingRepository defines the interface for billing data operations.
type BillingRepository interface {
	CreateInvoice(ctx context.Context, invoice *models.Invoice) error
	GetInvoiceByID(ctx context.Context, id string) (*models.Invoice, error)
	UpdateInvoiceStatus(ctx context.Context, id, status string) error
}

type postgresRepository struct {
	db *gorm.DB
}

// NewPostgresRepository creates a new instance of BillingRepository.
func NewPostgresRepository(db *gorm.DB) BillingRepository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) CreateInvoice(ctx context.Context, invoice *models.Invoice) error {
	return r.db.WithContext(ctx).Create(invoice).Error
}

func (r *postgresRepository) GetInvoiceByID(ctx context.Context, id string) (*models.Invoice, error) {
	var invoice models.Invoice
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&invoice).Error; err != nil {
		return nil, err
	}
	return &invoice, nil
}

func (r *postgresRepository) UpdateInvoiceStatus(ctx context.Context, id, status string) error {
	return r.db.WithContext(ctx).Model(&models.Invoice{}).Where("id = ?", id).Update("status", status).Error
}

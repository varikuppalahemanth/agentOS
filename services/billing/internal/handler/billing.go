package handler

import (
	"context"
	"log"
	"time"

	"github.com/agentOS/proto"
	"github.com/agentOS/services/billing/internal/models"
	"github.com/agentOS/services/billing/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

// BillingServiceServer implements the gRPC server for the Billing service.
type BillingServiceServer struct {
	agentos.UnimplementedBillingServiceServer
	Repo repository.BillingRepository
}

// NewBillingServiceServer creates a new Billing service server.
func NewBillingServiceServer(repo repository.BillingRepository) *BillingServiceServer {
	return &BillingServiceServer{Repo: repo}
}

// CreateInvoice creates a new invoice record.
func (s *BillingServiceServer) CreateInvoice(ctx context.Context, req *agentos.CreateInvoiceRequest) (*agentos.Invoice, error) {
	invoice := &models.Invoice{
		OrganizationID: req.OrganizationId,
		AmountCents:    req.AmountCents,
		Description:    req.Description,
		Status:         "pending",
	}

	if err := s.Repo.CreateInvoice(ctx, invoice); err != nil {
		log.Printf("Error creating invoice: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to create invoice")
	}

	return &agentos.Invoice{
		Id:             invoice.ID,
		OrganizationId: invoice.OrganizationID,
		AmountCents:    invoice.AmountCents,
		Status:         invoice.Status,
		CreatedAt:      invoice.CreatedAt.Format(time.RFC3339),
	}, nil
}

// GetInvoice retrieves an invoice by ID.
func (s *BillingServiceServer) GetInvoice(ctx context.Context, req *agentos.ID) (*agentos.Invoice, error) {
	invoice, err := s.Repo.GetInvoiceByID(ctx, req.Id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, status.Errorf(codes.NotFound, "invoice not found")
		}
		log.Printf("Error getting invoice: %v", err)
		return nil, status.Errorf(codes.Internal, "internal server error")
	}

	return &agentos.Invoice{
		Id:             invoice.ID,
		OrganizationId: invoice.OrganizationID,
		AmountCents:    invoice.AmountCents,
		Status:         invoice.Status,
		CreatedAt:      invoice.CreatedAt.Format(time.RFC3339),
	}, nil
}

// ProcessPayment simulates payment processing and updates invoice status.
func (s *BillingServiceServer) ProcessPayment(ctx context.Context, req *agentos.ProcessPaymentRequest) (*agentos.Invoice, error) {
	// 1. Get invoice
	invoice, err := s.Repo.GetInvoiceByID(ctx, req.InvoiceId)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "invoice not found")
	}

	// 2. Simulate payment gateway interaction (using payment_token)
	// In a real system, this would call Stripe/Braintree/etc.
	log.Printf("Processing payment for invoice %s with token %s...", req.InvoiceId, req.PaymentToken)

	// 3. Update status to 'paid'
	if err := s.Repo.UpdateInvoiceStatus(ctx, req.InvoiceId, "paid"); err != nil {
		log.Printf("Error updating invoice status: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to update invoice status")
	}

	invoice.Status = "paid" // Update local object for response

	return &agentos.Invoice{
		Id:             invoice.ID,
		OrganizationId: invoice.OrganizationID,
		AmountCents:    invoice.AmountCents,
		Status:         invoice.Status,
		CreatedAt:      invoice.CreatedAt.Format(time.RFC3339),
	}, nil
}

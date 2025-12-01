package handler

import (
	"context"
	"log"
	"time"

	"github.com/agentOS/proto"
	"github.com/agentOS/services/marketplace/internal/models"
	"github.com/agentOS/services/marketplace/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// MarketplaceServiceServer implements the gRPC server for the Marketplace service.
type MarketplaceServiceServer struct {
	agentos.UnimplementedMarketplaceServiceServer
	Repo repository.MarketplaceRepository
	// Clients for other services
	AgentsClient agentos.AgentsServiceClient
	SearchClient agentos.SearchServiceClient
	BillingClient agentos.BillingServiceClient
}

// NewMarketplaceServiceServer creates a new Marketplace service server.
func NewMarketplaceServiceServer(repo repository.MarketplaceRepository, agentsClient agentos.AgentsServiceClient, searchClient agentos.SearchServiceClient, billingClient agentos.BillingServiceClient) *MarketplaceServiceServer {
	return &MarketplaceServiceServer{
		Repo: repo,
		AgentsClient: agentsClient,
		SearchClient: searchClient,
		BillingClient: billingClient,
	}
}

// SearchAgents handles searching for agents in the marketplace.
func (s *MarketplaceServiceServer) SearchAgents(ctx context.Context, req *agentos.SearchAgentsRequest) (*agentos.SearchAgentsResponse, error) {
	// 1. Call SearchService (Meilisearch) to get agent IDs
	// This is a placeholder for the actual search logic
	log.Printf("Searching for agents with query: %s", req.Query)

	// Mock result for demonstration
	mockAgentID := "mock-agent-123"

	// 2. Call AgentsService to get agent details
	agentResp, err := s.AgentsClient.GetAgent(ctx, &agentos.ID{Id: mockAgentID})
	if err != nil {
		log.Printf("Error getting agent from AgentsService: %v", err)
		// If the agent is not found, we just skip it in a real search
	}

	listing := &agentos.AgentListing{
		Agent: agentResp,
		Rating: 4.5,
		PurchaseCount: 100,
	}

	return &agentos.SearchAgentsResponse{
		Listings: []*agentos.AgentListing{listing},
		TotalCount: 1,
	}, nil
}

// GetAgentListing retrieves a single agent listing with metadata.
func (s *MarketplaceServiceServer) GetAgentListing(ctx context.Context, req *agentos.ID) (*agentos.AgentListing, error) {
	// 1. Call AgentsService to get agent details
	agentResp, err := s.AgentsClient.GetAgent(ctx, req)
	if err != nil {
		return nil, err // Pass through error from AgentsService
	}

	// 2. Fetch additional marketplace data (e.g., reviews, purchase count)
	// Mock data for now
	return &agentos.AgentListing{
		Agent: agentResp,
		Rating: 4.8,
		PurchaseCount: 500,
	}, nil
}

// PurchaseAgent handles the purchase and licensing flow.
func (s *MarketplaceServiceServer) PurchaseAgent(ctx context.Context, req *agentos.PurchaseAgentRequest) (*agentos.PurchaseAgentResponse, error) {
	// 1. Get Agent details to check price
	agentResp, err := s.AgentsClient.GetAgent(ctx, &agentos.ID{Id: req.AgentId})
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "agent not found")
	}

	// 2. Create Invoice in Billing Service
	invoiceReq := &agentos.CreateInvoiceRequest{
		OrganizationId: req.OrganizationId,
		AmountCents:    agentResp.PriceCents,
		Description:    "Purchase of agent: " + agentResp.Name,
	}
	invoiceResp, err := s.BillingClient.CreateInvoice(ctx, invoiceReq)
	if err != nil {
		log.Printf("Error creating invoice: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to create invoice")
	}

	// 3. Process Payment (Simulated - in real life, this would involve a payment gateway)
	// For simplicity, we assume payment is successful immediately after invoice creation
	// In a real system, we would call BillingService.ProcessPayment with a token.

	// 4. Create License
	license := &models.License{
		AgentID:        req.AgentId,
		OrganizationID: req.OrganizationId,
		UserID:         req.UserId,
		TransactionID:  invoiceResp.Id, // Using invoice ID as transaction ID
		ValidUntil:     time.Now().AddDate(1, 0, 0), // 1 year license
	}

	if err := s.Repo.CreateLicense(ctx, license); err != nil {
		log.Printf("Error creating license: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to create license")
	}

	return &agentos.PurchaseAgentResponse{
		LicenseId: license.ID,
		TransactionId: invoiceResp.Id,
	}, nil
}

package handler

import (
	"context"
	"log"
	"time"

	"github.com/agentOS/proto"
	"github.com/agentOS/services/agents/internal/models"
	"github.com/agentOS/services/agents/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

// AgentsServiceServer implements the gRPC server for the Agents service.
type AgentsServiceServer struct {
	agentos.UnimplementedAgentsServiceServer
	Repo repository.AgentsRepository
}

// NewAgentsServiceServer creates a new Agents service server.
func NewAgentsServiceServer(repo repository.AgentsRepository) *AgentsServiceServer {
	return &AgentsServiceServer{Repo: repo}
}

// PublishAgent handles the publishing of a new agent.
func (s *AgentsServiceServer) PublishAgent(ctx context.Context, req *agentos.Agent) (*agentos.ID, error) {
	agent := &models.Agent{
		Name:         req.Name,
		Description:  req.Description,
		PublisherID:  req.PublisherId,
		Version:      req.Version,
		PriceCents:   req.PriceCents,
		LicenseModel: req.LicenseModel,
	}

	if err := s.Repo.CreateAgent(ctx, agent); err != nil {
		log.Printf("Error creating agent: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to publish agent")
	}

	// TODO: Trigger SearchService to index the new agent

	return &agentos.ID{Id: agent.ID}, nil
}

// GetAgent retrieves an agent by ID.
func (s *AgentsServiceServer) GetAgent(ctx context.Context, req *agentos.ID) (*agentos.Agent, error) {
	agent, err := s.Repo.GetAgentByID(ctx, req.Id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, status.Errorf(codes.NotFound, "agent not found")
		}
		log.Printf("Error getting agent: %v", err)
		return nil, status.Errorf(codes.Internal, "internal server error")
	}

	return &agentos.Agent{
		Id:           agent.ID,
		Name:         agent.Name,
		Description:  agent.Description,
		PublisherId:  agent.PublisherID,
		Version:      agent.Version,
		PriceCents:   agent.PriceCents,
		LicenseModel: agent.LicenseModel,
		CreatedAt:    agent.CreatedAt.Format(time.RFC3339),
	}, nil
}

// UpdateAgent updates an existing agent.
func (s *AgentsServiceServer) UpdateAgent(ctx context.Context, req *agentos.Agent) (*agentos.Empty, error) {
	agent, err := s.Repo.GetAgentByID(ctx, req.Id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, status.Errorf(codes.NotFound, "agent not found")
		}
		return nil, status.Errorf(codes.Internal, "failed to retrieve agent")
	}

	// Update fields
	agent.Name = req.Name
	agent.Description = req.Description
	agent.Version = req.Version
	agent.PriceCents = req.PriceCents
	agent.LicenseModel = req.LicenseModel

	if err := s.Repo.UpdateAgent(ctx, agent); err != nil {
		log.Printf("Error updating agent: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to update agent")
	}

	// TODO: Trigger SearchService to re-index the updated agent

	return &agentos.Empty{}, nil
}

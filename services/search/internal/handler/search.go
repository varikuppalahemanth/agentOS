package handler

import (
	"context"
	"log"
	"os"

	"github.com/agentOS/proto"
	"github.com/meilisearch/meilisearch-go"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SearchServiceServer implements the gRPC server for the Search service.
type SearchServiceServer struct {
	agentos.UnimplementedSearchServiceServer
	Client *meilisearch.Client
}

// NewSearchServiceServer creates a new Search service server.
func NewSearchServiceServer() *SearchServiceServer {
	meiliHost := os.Getenv("MEILI_HOST")
	meiliKey := os.Getenv("MEILI_MASTER_KEY")

	if meiliHost == "" {
		meiliHost = "http://meilisearch:7700" // Default from docker-compose
	}

	client := meilisearch.NewClient(meilisearch.ClientConfig{
		Host:   meiliHost,
		APIKey: meiliKey,
	})

	return &SearchServiceServer{Client: client}
}

// IndexAgent adds or updates an agent document in the search index.
func (s *SearchServiceServer) IndexAgent(ctx context.Context, req *agentos.IndexAgentRequest) (*agentos.Empty, error) {
	agent := req.Agent

	// Convert proto message to a map for Meilisearch
	doc := map[string]interface{}{
		"id":            agent.Id,
		"name":          agent.Name,
		"description":   agent.Description,
		"publisher_id":  agent.PublisherId,
		"version":       agent.Version,
		"price_cents":   agent.PriceCents,
		"license_model": agent.LicenseModel,
	}

	task, err := s.Client.Index("agents").AddDocuments([]map[string]interface{}{doc})
	if err != nil {
		log.Printf("Error indexing agent %s: %v", agent.Id, err)
		return nil, status.Errorf(codes.Internal, "failed to index agent")
	}

	log.Printf("Agent %s indexing task started: %d", agent.Id, task.UID)
	return &agentos.Empty{}, nil
}

// DeleteAgentIndex removes an agent document from the search index.
func (s *SearchServiceServer) DeleteAgentIndex(ctx context.Context, req *agentos.DeleteAgentIndexRequest) (*agentos.Empty, error) {
	task, err := s.Client.Index("agents").DeleteDocument(req.AgentId)
	if err != nil {
		log.Printf("Error deleting agent index %s: %v", req.AgentId, err)
		return nil, status.Errorf(codes.Internal, "failed to delete agent index")
	}

	log.Printf("Agent %s deletion task started: %d", req.AgentId, task.UID)
	return &agentos.Empty{}, nil
}

// Search is not implemented here as it's called internally by MarketplaceService.
// The MarketplaceService will handle the search query and combine results with DB data.

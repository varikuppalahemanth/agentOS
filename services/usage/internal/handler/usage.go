package handler

import (
	"context"
	"log"
	"time"

	"github.com/agentOS/proto"
	"github.com/agentOS/services/usage/internal/models"
	"github.com/agentOS/services/usage/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// UsageServiceServer implements the gRPC server for the Usage service.
type UsageServiceServer struct {
	agentos.UnimplementedUsageServiceServer
	Repo repository.UsageRepository
}

// NewUsageServiceServer creates a new Usage service server.
func NewUsageServiceServer(repo repository.UsageRepository) *UsageServiceServer {
	return &UsageServiceServer{Repo: repo}
}

// RecordUsage records a new usage event.
func (s *UsageServiceServer) RecordUsage(ctx context.Context, req *agentos.RecordUsageRequest) (*agentos.Empty, error) {
	record := &models.UsageRecord{
		OrganizationID: req.OrganizationId,
		AgentID:        req.AgentId,
		UnitsUsed:      req.UnitsUsed,
		Timestamp:      time.Now(),
	}

	if err := s.Repo.CreateUsageRecord(ctx, record); err != nil {
		log.Printf("Error creating usage record: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to record usage")
	}

	return &agentos.Empty{}, nil
}

// GetUsageReport retrieves a summary of usage for a given period.
func (s *UsageServiceServer) GetUsageReport(ctx context.Context, req *agentos.GetUsageReportRequest) (*agentos.GetUsageReportResponse, error) {
	start, err := time.Parse(time.RFC3339, req.StartDate)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid start_date format")
	}
	end, err := time.Parse(time.RFC3339, req.EndDate)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid end_date format")
	}

	records, err := s.Repo.GetUsageRecords(ctx, req.OrganizationId, start, end)
	if err != nil {
		log.Printf("Error getting usage records: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to retrieve usage report")
	}

	var totalUnits int32
	var protoRecords []*agentos.UsageRecord
	for _, rec := range records {
		totalUnits += rec.UnitsUsed
		protoRecords = append(protoRecords, &agentos.UsageRecord{
			Id:             rec.ID,
			OrganizationId: rec.OrganizationID,
			AgentId:        rec.AgentID,
			UnitsUsed:      rec.UnitsUsed,
			Timestamp:      rec.Timestamp.Format(time.RFC3339),
		})
	}

	return &agentos.GetUsageReportResponse{
		Records: protoRecords,
		TotalUnits: totalUnits,
	}, nil
}

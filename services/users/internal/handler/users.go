package handler

import (
	"context"
	"log"
	"time"

	"github.com/agentOS/proto"
	"github.com/agentOS/services/users/internal/models"
	"github.com/agentOS/services/users/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

// UsersServiceServer implements the gRPC server for the Users service.
type UsersServiceServer struct {
	agentos.UnimplementedUsersServiceServer
	Repo repository.UsersRepository
}

// NewUsersServiceServer creates a new Users service server.
func NewUsersServiceServer(repo repository.UsersRepository) *UsersServiceServer {
	return &UsersServiceServer{Repo: repo}
}

// GetUser retrieves a user by ID.
func (s *UsersServiceServer) GetUser(ctx context.Context, req *agentos.ID) (*agentos.User, error) {
	user, err := s.Repo.GetUserByID(ctx, req.Id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, status.Errorf(codes.NotFound, "user not found")
		}
		log.Printf("Error getting user: %v", err)
		return nil, status.Errorf(codes.Internal, "internal server error")
	}

	return &agentos.User{
		Id:             user.ID,
		Email:          user.Email,
		Username:       user.Username,
		OrganizationId: user.OrganizationID,
		Role:           user.Role,
		CreatedAt:      user.CreatedAt.Format(time.RFC3339),
	}, nil
}

// GetOrganization retrieves an organization by ID.
func (s *UsersServiceServer) GetOrganization(ctx context.Context, req *agentos.ID) (*agentos.Organization, error) {
	org, err := s.Repo.GetOrganizationByID(ctx, req.Id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, status.Errorf(codes.NotFound, "organization not found")
		}
		log.Printf("Error getting organization: %v", err)
		return nil, status.Errorf(codes.Internal, "internal server error")
	}

	return &agentos.Organization{
		Id:       org.ID,
		Name:     org.Name,
		OwnerId:  org.OwnerID,
		CreatedAt: org.CreatedAt.Format(time.RFC3339),
	}, nil
}

// CreateOrganization creates a new organization and assigns the owner.
func (s *UsersServiceServer) CreateOrganization(ctx context.Context, req *agentos.CreateOrganizationRequest) (*agentos.Organization, error) {
	// 1. Create organization model
	org := &models.Organization{
		Name:    req.Name,
		OwnerID: req.OwnerId,
	}

	// 2. Save organization
	if err := s.Repo.CreateOrganization(ctx, org); err != nil {
		log.Printf("Error creating organization: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to create organization")
	}

	// 3. Update owner's user record with the new organization ID
	if err := s.Repo.UpdateUserOrganization(ctx, req.OwnerId, org.ID); err != nil {
		log.Printf("Warning: Failed to update user %s with organization ID %s: %v", req.OwnerId, org.ID, err)
		// Decide if this should be a hard failure. For now, log warning and continue.
	}

	return &agentos.Organization{
		Id:       org.ID,
		Name:     org.Name,
		OwnerId:  org.OwnerID,
		CreatedAt: org.CreatedAt.Format(time.RFC3339),
	}, nil
}

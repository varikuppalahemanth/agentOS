package handler

import (
	"context"
	"errors"
	"log"
	"os"
	"time"

	"github.com/agentOS/proto"
	"github.com/agentOS/services/auth/internal/models"
	"github.com/agentOS/services/auth/internal/repository"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

// AuthServiceServer implements the gRPC server for the Auth service.
type AuthServiceServer struct {
	agentos.UnimplementedAuthServiceServer
	Repo repository.AuthRepository
}

// NewAuthServiceServer creates a new Auth service server.
func NewAuthServiceServer(repo repository.AuthRepository) *AuthServiceServer {
	return &AuthServiceServer{Repo: repo}
}

// Register handles new user registration.
func (s *AuthServiceServer) Register(ctx context.Context, req *agentos.RegisterRequest) (*agentos.AuthResponse, error) {
	// 1. Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("Error hashing password: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to hash password")
	}

	// 2. Create user model
	user := &models.User{
		Email:        req.Email,
		Username:     req.Username,
		PasswordHash: string(hashedPassword),
		// OrganizationID will be set by the Users service upon organization creation
	}

	// 3. Save user
	if err := s.Repo.CreateUser(ctx, user); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, status.Errorf(codes.AlreadyExists, "user with email or username already exists")
		}
		log.Printf("Error creating user: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to create user")
	}

	// 4. Generate token (simplified for now)
	token, refreshToken, err := s.generateTokens(user.ID, user.OrganizationID, user.Role)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to generate tokens")
	}

	return &agentos.AuthResponse{
		UserId:       user.ID,
		Token:        token,
		RefreshToken: refreshToken,
	}, nil
}

// Login handles user login and token generation.
func (s *AuthServiceServer) Login(ctx context.Context, req *agentos.LoginRequest) (*agentos.AuthResponse, error) {
	// 1. Get user by email
	user, err := s.Repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.NotFound, "invalid credentials")
		}
		log.Printf("Error getting user: %v", err)
		return nil, status.Errorf(codes.Internal, "internal server error")
	}

	// 2. Compare password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, status.Errorf(codes.NotFound, "invalid credentials")
	}

	// 3. Generate token
	token, refreshToken, err := s.generateTokens(user.ID, user.OrganizationID, user.Role)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to generate tokens")
	}

	return &agentos.AuthResponse{
		UserId:       user.ID,
		Token:        token,
		RefreshToken: refreshToken,
	}, nil
}

// ValidateToken validates a JWT and returns user/org info.
func (s *AuthServiceServer) ValidateToken(ctx context.Context, req *agentos.ValidateTokenRequest) (*agentos.ValidateTokenResponse, error) {
	// TODO: Implement actual JWT validation logic
	// For now, a simple placeholder
	if req.Token == "valid-token" {
		return &agentos.ValidateTokenResponse{
			UserId:         "user-123",
			OrganizationId: "org-456",
			Role:           "user",
			IsValid:        true,
		}, nil
	}

	return &agentos.ValidateTokenResponse{
		IsValid: false,
	}, nil
}

// generateTokens is a placeholder for actual JWT generation.
func (s *AuthServiceServer) generateTokens(userID, orgID, role string) (string, string, error) {
	// In a real application, this would use a library like "github.com/golang-jwt/jwt/v5"
	// and sign the token with a secret key from the environment (os.Getenv("JWT_SECRET")).
	// For now, we return placeholders.
	_ = os.Getenv("JWT_SECRET")
	_ = time.Now().Add(time.Hour * 24).Unix() // Expiration
	return "valid-token", "valid-refresh-token", nil
}

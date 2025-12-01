package main

import (
	"log"
	"net/http"
	"os"

	"github.com/agentOS/proto"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// ServiceClients holds the gRPC clients for all microservices.
type ServiceClients struct {
	AuthClient proto.AuthServiceClient
	UsersClient proto.UsersServiceClient
	// Add other clients here
}

func initClients() *ServiceClients {
	// Helper function to create a gRPC connection
	newConn := func(addrEnv string) *grpc.ClientConn {
		addr := os.Getenv(addrEnv)
		if addr == "" {
			log.Fatalf("Environment variable %s not set", addrEnv)
		}
		conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			log.Fatalf("did not connect to %s: %v", addr, err)
		}
		return conn
	}

	// Connect to services
	authConn := newConn("AUTH_SERVICE_ADDR")
	usersConn := newConn("USERS_SERVICE_ADDR")
	// Add other connections here

	return &ServiceClients{
		AuthClient: proto.NewAuthServiceClient(authConn),
		UsersClient: proto.NewUsersServiceClient(usersConn),
		// Add other clients here
	}
}

func main() {
	// Set the Gin mode to release for production
	gin.SetMode(gin.ReleaseMode)

	// Initialize gRPC clients
	clients := initClients()

	r := gin.Default()

	// Simple health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"service": "agentOS-gateway",
		})
	})

	// --- API Endpoints ---

	// Auth Endpoints
	r.POST("/api/v1/auth/register", func(c *gin.Context) {
		var req proto.RegisterRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		resp, err := clients.AuthClient.Register(c, &req)
		if err != nil {
			// Proper error handling for gRPC status codes is needed here
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, resp)
	})

	// TODO: Add more endpoints (Login, Marketplace, etc.)

	log.Println("Starting API Gateway on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}


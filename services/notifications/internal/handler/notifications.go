package handler

import (
	"context"
	"log"
	"os"

	"github.com/agentOS/proto"
	"github.com/go-redis/redis/v8"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// NotificationsServiceServer implements the gRPC server for the Notifications service.
type NotificationsServiceServer struct {
	agentos.UnimplementedNotificationsServiceServer
	RedisClient *redis.Client
}

// NewNotificationsServiceServer creates a new Notifications service server.
func NewNotificationsServiceServer() *NotificationsServiceServer {
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "redis:6379" // Default from docker-compose
	}

	rdb := redis.NewClient(&redis.Options{
		Addr: redisAddr,
		Password: "", // no password set
		DB: 0,        // use default DB
	})

	return &NotificationsServiceServer{RedisClient: rdb}
}

// SendNotification queues a notification for processing.
func (s *NotificationsServiceServer) SendNotification(ctx context.Context, req *agentos.SendNotificationRequest) (*agentos.Empty, error) {
	// 1. Validate request
	if req.UserId == "" || req.Body == "" {
		return nil, status.Errorf(codes.InvalidArgument, "user_id and body are required")
	}

	// 2. Marshal the request into a JSON string (simplified for this example)
	// In a real system, we would use a proper JSON or Protocol Buffer marshaler.
	notificationPayload := req.UserId + "|" + req.Type + "|" + req.Subject + "|" + req.Body

	// 3. Publish the payload to a Redis queue (Pub/Sub or List/Stream)
	// Using a simple List (queue) for demonstration
	queueName := "notifications_queue"
	if req.Type == "email" {
		queueName = "email_queue"
	}

	err := s.RedisClient.LPush(ctx, queueName, notificationPayload).Err()
	if err != nil {
		log.Printf("Error pushing notification to Redis queue %s: %v", queueName, err)
		return nil, status.Errorf(codes.Internal, "failed to queue notification")
	}

	log.Printf("Notification for user %s queued to %s", req.UserId, queueName)

	return &agentos.Empty{}, nil
}

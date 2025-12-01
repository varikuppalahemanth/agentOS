package main

import (\n    "log"\n    "net"\n    "os"\n\n    "github.com/agentOS/proto"\n    "github.com/agentOS/services/marketplace/internal/handler"\n    "github.com/agentOS/services/marketplace/internal/models"\n    "github.com/agentOS/services/marketplace/internal/repository"\n    "github.com/agentOS/services/common"\n    "google.golang.org/grpc"\n)

func main() {\n    db := common.InitDB(&models.License{})\n\n    repo := repository.NewPostgresRepository(db)\n    handler := handler.NewMarketplaceServiceServer(repo)\n\n    port := os.Getenv("SERVICE_PORT")\n    if port == "" {\n        port = "50054"\n    }\n    lis, err := net.Listen("tcp", ":"+port)\n    if err != nil {\n        log.Fatalf("failed to listen: %v", err)\n    }\n\n    s := grpc.NewServer()\n    agentos.RegisterMarketplaceServiceServer(s, handler)\n\n    log.Printf("marketplace service listening on port %s", port)\n    if err := s.Serve(lis); err != nil {\n        log.Fatalf("failed to serve: %v", err)\n    }\n}

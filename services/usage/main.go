package main

import (\n    "log"\n    "net"\n    "os"\n\n    "github.com/agentOS/proto"\n    "github.com/agentOS/services/usage/internal/handler"\n    "github.com/agentOS/services/usage/internal/models"\n    "github.com/agentOS/services/usage/internal/repository"\n    "github.com/agentOS/services/common"\n    "google.golang.org/grpc"\n)

func main() {\n    db := common.InitDB(&models.UsageRecord{})\n\n    repo := repository.NewPostgresRepository(db)\n    handler := handler.NewUsageServiceServer(repo)\n\n    port := os.Getenv("SERVICE_PORT")\n    if port == "" {\n        port = "50056"\n    }\n    lis, err := net.Listen("tcp", ":"+port)\n    if err != nil {\n        log.Fatalf("failed to listen: %v", err)\n    }\n\n    s := grpc.NewServer()\n    agentos.RegisterUsageServiceServer(s, handler)\n\n    log.Printf("usage service listening on port %s", port)\n    if err := s.Serve(lis); err != nil {\n        log.Fatalf("failed to serve: %v", err)\n    }\n}

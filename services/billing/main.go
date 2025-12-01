package main

import (\n    "log"\n    "net"\n    "os"\n\n    "github.com/agentOS/proto"\n    "github.com/agentOS/services/billing/internal/handler"\n    "github.com/agentOS/services/billing/internal/models"\n    "github.com/agentOS/services/billing/internal/repository"\n    "github.com/agentOS/services/common"\n    "google.golang.org/grpc"\n)

func main() {\n    db := common.InitDB(&models.Invoice{})\n\n    repo := repository.NewPostgresRepository(db)\n    handler := handler.NewBillingServiceServer(repo)\n\n    port := os.Getenv("SERVICE_PORT")\n    if port == "" {\n        port = "50055"\n    }\n    lis, err := net.Listen("tcp", ":"+port)\n    if err != nil {\n        log.Fatalf("failed to listen: %v", err)\n    }\n\n    s := grpc.NewServer()\n    agentos.RegisterBillingServiceServer(s, handler)\n\n    log.Printf("billing service listening on port %s", port)\n    if err := s.Serve(lis); err != nil {\n        log.Fatalf("failed to serve: %v", err)\n    }\n}

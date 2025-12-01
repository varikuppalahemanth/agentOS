package main

import (\n    "log"\n    "net"\n    "os"\n\n    "github.com/agentOS/proto"\n    "github.com/agentOS/services/users/internal/handler"\n    "github.com/agentOS/services/users/internal/models"\n    "github.com/agentOS/services/users/internal/repository"\n    "github.com/agentOS/services/common"\n    "google.golang.org/grpc"\n)

func main() {\n    db := common.InitDB(&models.User{}, models.Organization{})\n\n    repo := repository.NewPostgresRepository(db)\n    handler := handler.NewUsersServiceServer(repo)\n\n    port := os.Getenv("SERVICE_PORT")\n    if port == "" {\n        port = "50052"\n    }\n    lis, err := net.Listen("tcp", ":"+port)\n    if err != nil {\n        log.Fatalf("failed to listen: %v", err)\n    }\n\n    s := grpc.NewServer()\n    agentos.RegisterUsersServiceServer(s, handler)\n\n    log.Printf("users service listening on port %s", port)\n    if err := s.Serve(lis); err != nil {\n        log.Fatalf("failed to serve: %v", err)\n    }\n}

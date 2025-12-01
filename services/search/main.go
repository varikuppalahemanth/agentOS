package main

import (\n    "log"\n    "net"\n    "os"\n\n    "github.com/agentOS/proto"\n    "github.com/agentOS/services/search/internal/handler"\n    "google.golang.org/grpc"\n)

func main() {\n    handler := handler.NewSearchServiceServer()\n\n    port := os.Getenv("SERVICE_PORT")\n    if port == "" {\n        port = "50057"\n    }\n    lis, err := net.Listen("tcp", ":"+port)\n    if err != nil {\n        log.Fatalf("failed to listen: %v", err)\n    }\n\n    s := grpc.NewServer()\n    agentos.RegisterSearchServiceServer(s, handler)\n\n    log.Printf("search service listening on port %s", port)\n    if err := s.Serve(lis); err != nil {\n        log.Fatalf("failed to serve: %v", err)\n    }\n}

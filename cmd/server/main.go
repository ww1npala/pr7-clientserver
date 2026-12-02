package main

import (
	"log"
	"media-service/internal/server"
	mediapb "media-service/proto"
	"net"

	"google.golang.org/grpc"
)

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen on :50051: %v", err)
	}

	grpcServer := grpc.NewServer()
	mediapb.RegisterMediaServiceServer(grpcServer, server.NewMediaServer())

	log.Println("[SERVER] Starting Media Processing gRPC service on :50051...")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve gRPC: %v", err)
	}
}

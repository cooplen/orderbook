package main

import (
	"log"
	"net"

	"github.com/cooplen/orderbook/internal/services"
	pb "github.com/cooplen/orderbook/pkg/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	// Create a TCP listener on port 50051
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	// Register the OrderService with the gRPC server
	pb.RegisterOrderServiceServer(grpcServer, &services.OrderService{})

	// Enable gRPC reflection for debugging and testing
	reflection.Register(grpcServer)

	log.Printf("order-service is listening at %s", lis.Addr())

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

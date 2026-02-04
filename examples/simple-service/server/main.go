package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	hellov1 "github.com/zakirkun/grpc-sdk/examples/simple-service/proto/hello/v1"
	"github.com/zakirkun/grpc-sdk/pkg/interceptor"
	"github.com/zakirkun/grpc-sdk/pkg/server"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// HelloServiceImpl implements the HelloService
type HelloServiceImpl struct {
	hellov1.UnimplementedHelloServiceServer
}

// SayHello implements the SayHello RPC method
func (s *HelloServiceImpl) SayHello(ctx context.Context, req *hellov1.HelloRequest) (*hellov1.HelloResponse, error) {
	log.Printf("Received request from: %s", req.Name)

	if req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "name cannot be empty")
	}

	return &hellov1.HelloResponse{
		Message:   "Hello, " + req.Name + "!",
		Timestamp: time.Now().Unix(),
	}, nil
}

func main() {
	log.Println("Starting gRPC server...")

	// Create server with interceptors
	srv, err := server.New(
		server.WithPort(50051),
		server.WithUnaryInterceptor(interceptor.RecoveryInterceptor()),
		server.WithUnaryInterceptor(interceptor.ServerLoggingInterceptor()),
		server.WithHealthCheck(true),
		server.WithReflection(true),
	)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}

	// Register service implementation
	hellov1.RegisterHelloServiceServer(srv.GetGRPCServer(), &HelloServiceImpl{})

	// Start server
	if err := srv.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	log.Printf("Server listening on %s", srv.Address())

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown with 5 second timeout
	if err := srv.Shutdown(5 * time.Second); err != nil {
		log.Printf("Error during shutdown: %v", err)
	}

	log.Println("Server stopped")
}

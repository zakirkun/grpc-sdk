package main

import (
	"context"
	"log"
	"time"

	hellov1 "github.com/zakirkun/grpc-sdk/examples/simple-service/proto/hello/v1"
	"github.com/zakirkun/grpc-sdk/pkg/client"
	"github.com/zakirkun/grpc-sdk/pkg/interceptor"
)

func main() {
	log.Println("Starting gRPC client...")

	// Create client with interceptors
	baseClient, err := client.New(
		"localhost:50051",
		client.WithDialTimeout(10*time.Second),
		client.WithRequestTimeout(30*time.Second),
		client.WithUnaryInterceptor(interceptor.LoggingInterceptor()),
		client.WithUnaryInterceptor(interceptor.RetryInterceptor(nil)),
	)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer baseClient.Close()

	// Create Hello service client using generated code
	helloClient := hellov1.NewHelloServiceClient(baseClient.Conn())

	// Call SayHello
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	log.Println("Sending SayHello request...")

	resp, err := helloClient.SayHello(ctx, &hellov1.HelloRequest{
		Name: "World",
	})
	if err != nil {
		log.Fatalf("Failed to call SayHello: %v", err)
	}

	log.Printf("Response: %s (timestamp: %d)", resp.Message, resp.Timestamp)

	// Try another request
	log.Println("\nSending another SayHello request...")

	resp2, err := helloClient.SayHello(ctx, &hellov1.HelloRequest{
		Name: "gRPC SDK User",
	})
	if err != nil {
		log.Fatalf("Failed to call SayHello: %v", err)
	}

	log.Printf("Response: %s (timestamp: %d)", resp2.Message, resp2.Timestamp)

	// Test with empty name (should fail)
	log.Println("\nTesting with empty name...")

	_, err = helloClient.SayHello(ctx, &hellov1.HelloRequest{
		Name: "",
	})
	if err != nil {
		log.Printf("Expected error received: %v", err)
	}

	log.Println("\nClient completed successfully!")
}

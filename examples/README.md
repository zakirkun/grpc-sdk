# Examples

This directory contains complete working examples demonstrating how to use the gRPC SDK for both client and server implementations.

## Simple Service Example

Location: [`simple-service/`](simple-service/)

A minimal example showing:
- ✅ Proto definition for a Hello service
- ✅ Server implementation with interceptors
- ✅ Client implementation with retry logic
- ✅ Health checks and reflection
- ✅ Graceful shutdown

### Running the Example

**1. Generate Proto Code** (already done, but you can regenerate):
```bash
cd ../..
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       examples/simple-service/proto/hello/v1/hello.proto
```

**2. Start the Server**:
```bash
cd examples/simple-service/server
go run main.go
```

Output:
```
Starting gRPC server...
Server listening on [::]:50051
```

**3. Run the Client** (in another terminal):
```bash
cd examples/simple-service/client
go run main.go
```

Output:
```
Starting gRPC client...
Sending SayHello request...
[gRPC Client] --> /hello.v1.HelloService/SayHello Request: name:"World"
[gRPC Client] <-- /hello.v1.HelloService/SayHello Response: message:"Hello, World!" timestamp:1707048123
Response: Hello, World! (timestamp: 1707048123)
```

## Key Concepts Demonstrated

### 1. Bringing Your Own Proto

The examples show how to use the SDK with **your own gRPC services**. The SDK provides infrastructure, you provide the business logic.

### 2. Server Setup

```go
// Create server with interceptors
srv, _ := server.New(
    server.WithPort(50051),
    server.WithUnaryInterceptor(interceptor.RecoveryInterceptor()),
    server.WithUnaryInterceptor(interceptor.ServerLoggingInterceptor()),
)

// Register your service implementation
hellov1.RegisterHelloServiceServer(srv.GetGRPCServer(), &HelloServiceImpl{})

// Start and handle graceful shutdown
srv.Start()
defer srv.Shutdown(5 * time.Second)
```

### 3. Client Setup

```go
// Create client with retry and logging
baseClient, _ := client.New(
    "localhost:50051",
    client.WithUnaryInterceptor(interceptor.LoggingInterceptor()),
    client.WithUnaryInterceptor(interceptor.RetryInterceptor(nil)),
)
defer baseClient.Close()

// Use generated client stub
helloClient := hellov1.NewHelloServiceClient(baseClient.Conn())
resp, _ := helloClient.SayHello(ctx, &hellov1.HelloRequest{Name: "World"})
```

### 4. Interceptor Benefits

The examples show how interceptors automatically add:
- **Panic recovery** - Prevents server crashes
- **Logging** - Request/response visibility
- **Retry logic** - Automatic retry on transient failures
- **Error handling** - Consistent error responses

## Creating Your Own Service

1. **Define your proto**:
```protobuf
syntax = "proto3";

package myservice.v1;

service MyService {
  rpc DoSomething(Request) returns (Response);
}
```

2. **Generate code**:
```bash
protoc --go_out=. --go-grpc_out=. myservice.proto
```

3. **Implement server**:
```go
type MyServiceImpl struct {
    myservicev1.UnimplementedMyServiceServer
}

func (s *MyServiceImpl) DoSomething(ctx context.Context, req *myservicev1.Request) (*myservicev1.Response, error) {
    // Your logic here
    return &myservicev1.Response{}, nil
}
```

4. **Use SDK for infrastructure** (as shown in examples)

## Next Steps

- Check the main [README](../README.md) for full API reference
- Explore interceptor options for auth, metrics, tracing
- Configure TLS for production deployment
- Add custom interceptors for your use case

---

**Need help?** Open an issue or check the SDK documentation!

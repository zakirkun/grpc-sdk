# gRPC SDK for Golang

A production-ready, flexible gRPC SDK for both **client** and **server** implementations in Go. This SDK provides a clean, extensible foundation for building gRPC microservices with built-in interceptors, error handling, and lifecycle management.

[![Go Version](https://img.shields.io/badge/go-%3E%3D1.24-blue)](https://golang.org/dl/)
[![License](https://img.shields.io/badge/license-MIT-green)](LICENSE)

## ✨ Features

### Client-Side
- 🔌 Connection management with automatic retries
- 🔐 TLS support with custom certificates
- ⏱️ Configurable timeouts and keep-alive
- 🎯 Flexible interceptor chaining
- 📝 Built-in logging with custom logger support
- 🔄 Automatic retry with exponential backoff
- 🚨 Rich error handling and status code helpers

### Server-Side
- 🚀 Simple server creation with lifecycle management
- 🔒 TLS configuration support
- 🛡️ Panic recovery with stack traces
- 📊 Health check service
- 🔍 Reflection service for debugging
- 🔑 Authentication interceptors (Bearer, API Key)
- 📝 Server-side logging interceptors
- ⚙️ Graceful shutdown

## 📦 Installation

```bash
go get github.com/zakirkun/grpc-sdk
```

## 🚀 Quick Start

### Server Example

```go
package main

import (
	"context"
	"log"

	hellov1 "your-project/proto/hello/v1"
	"github.com/zakirkun/grpc-sdk/pkg/server"
	"github.com/zakirkun/grpc-sdk/pkg/interceptor"
)

// Implement your service
type HelloServiceImpl struct {
	hellov1.UnimplementedHelloServiceServer
}

func (s *HelloServiceImpl) SayHello(ctx context.Context, req *hellov1.HelloRequest) (*hellov1.HelloResponse, error) {
	return &hellov1.HelloResponse{
		Message: "Hello, " + req.Name + "!",
	}, nil
}

func main() {
	// Create server with interceptors
	srv, _ := server.New(
		server.WithPort(50051),
		server.WithUnaryInterceptor(interceptor.RecoveryInterceptor()),
		server.WithUnaryInterceptor(interceptor.ServerLoggingInterceptor()),
	)

	// Register your service
	hellov1.RegisterHelloServiceServer(srv.GetGRPCServer(), &HelloServiceImpl{})

	// Start server
	srv.Start()
	log.Println("Server running on :50051")

	// Graceful shutdown
	defer srv.Shutdown(5 * time.Second)
}
```

### Client Example

```go
package main

import (
	"context"
	"log"

	hellov1 "your-project/proto/hello/v1"
	"github.com/zakirkun/grpc-sdk/pkg/client"
	"github.com/zakirkun/grpc-sdk/pkg/interceptor"
)

func main() {
	// Create client with interceptors
	baseClient, _ := client.New(
		"localhost:50051",
		client.WithUnaryInterceptor(interceptor.LoggingInterceptor()),
		client.WithUnaryInterceptor(interceptor.RetryInterceptor(nil)),
	)
	defer baseClient.Close()

	// Create service client
	helloClient := hellov1.NewHelloServiceClient(baseClient.Conn())

	// Make request
	resp, _ := helloClient.SayHello(context.Background(), &hellov1.HelloRequest{
		Name: "World",
	})

	log.Printf("Response: %s", resp.Message)
}
```

## 📖 Core Concepts

### Bring Your Own Proto

This SDK is **completely generic** - it works with any gRPC service. Simply:

1. **Define your proto files**
2. **Generate Go code** with `protoc`
3. **Use the SDK** for client or server infrastructure

### Functional Options Pattern

Both client and server use the functional options pattern for flexible configuration:

```go
// Client options
client.New(
	"localhost:50051",
	client.WithDialTimeout(10*time.Second),
	client.WithTLS("cert.pem", "key.pem", "ca.pem"),
	client.WithUnaryInterceptor(myInterceptor),
)

// Server options
server.New(
	server.WithPort(50051),
	server.WithMaxConcurrentStreams(100),
	server.WithHealthCheck(true),
)
```

### Interceptor Chaining

Interceptors are executed in the order they're added:

```go
server.New(
	server.WithUnaryInterceptor(interceptor.RecoveryInterceptor()),      // 1. Panic recovery
	server.WithUnaryInterceptor(interceptor.BearerAuthInterceptor(auth)), // 2. Authentication
	server.WithUnaryInterceptor(interceptor.ServerLoggingInterceptor()),  // 3. Logging
)
```

## 🔧 Configuration

### Client Options

| Option | Description |
|--------|-------------|
| `WithDialTimeout(duration)` | Connection timeout |
| `WithRequestTimeout(duration)` | Request timeout |
| `WithTLS(cert, key, ca)` | Enable TLS |
| `WithUnaryInterceptor(fn)` | Add unary interceptor |
| `WithStreamInterceptor(fn)` | Add stream interceptor |
| `WithKeepAlive(time, timeout)` | Keep-alive settings |
| `WithMaxRecvMsgSize(size)` | Max receive message size |
| `WithMaxSendMsgSize(size)` | Max send message size |

### Server Options

| Option | Description |
|--------|-------------|
| `WithPort(port)` | Server port |
| `WithAddress(addr)` | Full address (e.g., ":50051") |
| `WithTLS(cert, key)` | Enable TLS |
| `WithUnaryInterceptor(fn)` | Add unary interceptor |
| `WithStreamInterceptor(fn)` | Add stream interceptor |
| `WithHealthCheck(enable)` | Enable health check service |
| `WithReflection(enable)` | Enable reflection service |
| `WithMaxConcurrentStreams(n)` | Max concurrent streams |

## 🛡️ Error Handling

The SDK provides rich error handling helpers:

```go
import "github.com/zakirkun/grpc-sdk/pkg/errors"

_, err := client.DoSomething()
if err != nil {
	if errors.IsNotFound(err) {
		// Handle not found
	} else if errors.IsUnauthenticated(err) {
		// Handle auth error
	}
}
```

Available helpers:
- `IsNotFound(err)` - 404 errors
- `IsAlreadyExists(err)` - Duplicate resource
- `IsInvalidArgument(err)` - Bad request
- `IsUnauthenticated(err)` - Auth required
- `IsPermissionDenied(err)` - Forbidden
- `IsUnavailable(err)` - Service unavailable
- `IsDeadlineExceeded(err)` - Timeout

## 🔌 Built-in Interceptors

### Client Interceptors

**Logging Interceptor**
```go
client.WithUnaryInterceptor(interceptor.LoggingInterceptor())
```

**Retry Interceptor**
```go
policy := &interceptor.RetryPolicy{
	MaxAttempts:       3,
	InitialBackoff:    100 * time.Millisecond,
	MaxBackoff:        5 * time.Second,
	BackoffMultiplier: 2.0,
	RetryableStatusCodes: []codes.Code{
		codes.Unavailable,
		codes.DeadlineExceeded,
	},
}
client.WithUnaryInterceptor(interceptor.RetryInterceptor(policy))
```

### Server Interceptors

**Recovery Interceptor** (Panic recovery)
```go
server.WithUnaryInterceptor(interceptor.RecoveryInterceptor())
```

**Server Logging**
```go
server.WithUnaryInterceptor(interceptor.ServerLoggingInterceptor())
```

**Authentication**
```go
authFunc := func(ctx context.Context, token string) (context.Context, error) {
	// Validate token and return new context with user info
	return context.WithValue(ctx, "user_id", "123"), nil
}
server.WithUnaryInterceptor(interceptor.BearerAuthInterceptor(authFunc))
```

## 📚 Examples

Check the [`examples/`](examples/) directory for complete working examples:

- **`simple-service/`** - Basic client and server with a Hello service
  - Demonstrates proto definition, code generation, server implementation, and client usage
  - Shows health checks and reflection service

## 🏗️ Project Structure

```
grpc-sdk/
├── pkg/
│   ├── client/          # Client infrastructure
│   ├── server/          # Server infrastructure
│   ├── errors/          # Error handling utilities
│   └── interceptor/     # Built-in interceptors
├── examples/
│   └── simple-service/  # Example service
│       ├── proto/       # Proto definitions
│       ├── server/      # Server implementation
│       └── client/      # Client implementation
├── Makefile             # Build commands
└── README.md
```

## 🧪 Testing

Run all tests:

```bash
make test
```

With coverage:

```bash
make test-coverage
```

## 🔨 Development

### Prerequisites

- Go 1.24+
- Protocol Buffers compiler (`protoc`)
- Required protoc plugins:
  ```bash
  go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
  go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
  ```

### Makefile Commands

```bash
make help           # Show all commands
make generate       # Generate proto code
make test           # Run tests
make lint           # Run linters
make tidy           # Clean dependencies
```

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

Built with:
- [gRPC-Go](https://github.com/grpc/grpc-go)
- [Protocol Buffers](https://developers.google.com/protocol-buffers)

## 💡 Tips

### Using with Your Own Services

1. **Create your proto files** in your project
2. **Generate code**: `protoc --go_out=. --go-grpc_out=. your-service.proto`
3. **Use SDK for infrastructure**:
   - Server: Create server, register your service, start it
   - Client: Create client, use generated client stub

### Production Deployment

- Enable TLS for secure communication
- Use health checks for Kubernetes probes
- Configure appropriate timeouts and limits
- Add custom interceptors for metrics, tracing
- Implement graceful shutdown

### Performance Tuning

- Adjust `MaxConcurrentStreams` based on load
- Configure message size limits
- Enable connection pooling
- Use streaming for large data transfers

---

**Happy gRPC Coding!** 🚀

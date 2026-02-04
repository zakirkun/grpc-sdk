package server

import (
	"context"
	"fmt"
	"net"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

// Server wraps a gRPC server with lifecycle management
type Server struct {
	grpcServer *grpc.Server
	listener   net.Listener
	options    *Options
}

// New creates a new gRPC server
func New(opts ...Option) (*Server, error) {
	options := DefaultOptions()
	for _, opt := range opts {
		opt(options)
	}

	// Build server options
	serverOpts := buildServerOptions(options)

	// Create gRPC server
	grpcServer := grpc.NewServer(serverOpts...)

	// Register health check service if enabled
	if options.EnableHealthCheck {
		healthServer := health.NewServer()
		grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)
	}

	// Register reflection service if enabled
	if options.EnableReflection {
		reflection.Register(grpcServer)
	}

	return &Server{
		grpcServer: grpcServer,
		options:    options,
	}, nil
}

// RegisterService registers a gRPC service implementation
func (s *Server) RegisterService(desc *grpc.ServiceDesc, impl interface{}) {
	s.grpcServer.RegisterService(desc, impl)
}

// GetGRPCServer returns the underlying gRPC server for advanced usage
func (s *Server) GetGRPCServer() *grpc.Server {
	return s.grpcServer
}

// Start starts the gRPC server
func (s *Server) Start() error {
	listener, err := net.Listen("tcp", s.options.Address)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", s.options.Address, err)
	}

	s.listener = listener

	// Start server in goroutine
	go func() {
		if err := s.grpcServer.Serve(listener); err != nil {
			// Log error if needed
		}
	}()

	return nil
}

// Stop gracefully stops the server
func (s *Server) Stop(ctx context.Context) error {
	if s.grpcServer == nil {
		return nil
	}

	// Create a channel to signal when graceful stop is done
	stopped := make(chan struct{})

	go func() {
		s.grpcServer.GracefulStop()
		close(stopped)
	}()

	// Wait for graceful stop or context timeout
	select {
	case <-ctx.Done():
		// Force stop if context times out
		s.grpcServer.Stop()
		return ctx.Err()
	case <-stopped:
		return nil
	}
}

// Shutdown stops the server with a timeout
func (s *Server) Shutdown(timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	return s.Stop(ctx)
}

// Address returns the server's listening address
func (s *Server) Address() string {
	if s.listener != nil {
		return s.listener.Addr().String()
	}
	return s.options.Address
}

// buildServerOptions builds gRPC server options from SDK options
func buildServerOptions(opts *Options) []grpc.ServerOption {
	serverOpts := make([]grpc.ServerOption, 0)

	// TLS configuration
	if opts.UseTLS {
		creds, err := loadServerTLSCredentials(opts)
		if err == nil {
			serverOpts = append(serverOpts, grpc.Creds(creds))
		}
	}

	// Unary interceptors
	if len(opts.UnaryInterceptors) > 0 {
		serverOpts = append(serverOpts, grpc.ChainUnaryInterceptor(opts.UnaryInterceptors...))
	}

	// Stream interceptors
	if len(opts.StreamInterceptors) > 0 {
		serverOpts = append(serverOpts, grpc.ChainStreamInterceptor(opts.StreamInterceptors...))
	}

	// Message size limits
	if opts.MaxRecvMsgSize > 0 {
		serverOpts = append(serverOpts, grpc.MaxRecvMsgSize(opts.MaxRecvMsgSize))
	}
	if opts.MaxSendMsgSize > 0 {
		serverOpts = append(serverOpts, grpc.MaxSendMsgSize(opts.MaxSendMsgSize))
	}

	// Connection timeout
	if opts.ConnectionTimeout > 0 {
		serverOpts = append(serverOpts, grpc.ConnectionTimeout(opts.ConnectionTimeout))
	}

	// Max concurrent streams
	if opts.MaxConcurrentStreams > 0 {
		serverOpts = append(serverOpts, grpc.MaxConcurrentStreams(opts.MaxConcurrentStreams))
	}

	// Additional server options
	serverOpts = append(serverOpts, opts.ServerOptions...)

	return serverOpts
}

// loadServerTLSCredentials loads TLS credentials for the server
func loadServerTLSCredentials(opts *Options) (credentials.TransportCredentials, error) {
	// Load server certificate and key
	creds, err := credentials.NewServerTLSFromFile(opts.CertFile, opts.KeyFile)
	if err != nil {
		return nil, fmt.Errorf("failed to load TLS credentials: %w", err)
	}

	return creds, nil
}

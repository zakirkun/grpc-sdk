package server

import (
	"fmt"
	"time"

	"google.golang.org/grpc"
)

// Options holds configuration options for the gRPC server
type Options struct {
	// Address to listen on (e.g., ":50051" or "localhost:50051")
	Address string

	// TLS configuration
	UseTLS   bool
	CertFile string
	KeyFile  string

	// Unary interceptors
	UnaryInterceptors []grpc.UnaryServerInterceptor

	// Stream interceptors
	StreamInterceptors []grpc.StreamServerInterceptor

	// Additional server options
	ServerOptions []grpc.ServerOption

	// Connection timeout
	ConnectionTimeout time.Duration

	// Max receive message size (in bytes)
	MaxRecvMsgSize int

	// Max send message size (in bytes)
	MaxSendMsgSize int

	// Max concurrent streams
	MaxConcurrentStreams uint32

	// Enable health check service
	EnableHealthCheck bool

	// Enable reflection service
	EnableReflection bool

	// Keep alive enforcement policy
	KeepAliveTime    time.Duration
	KeepAliveTimeout time.Duration
}

// Option is a function that configures Options
type Option func(*Options)

// DefaultOptions returns default server options
func DefaultOptions() *Options {
	return &Options{
		Address:              ":50051",
		UseTLS:               false,
		MaxRecvMsgSize:       4 * 1024 * 1024, // 4MB
		MaxSendMsgSize:       4 * 1024 * 1024, // 4MB
		MaxConcurrentStreams: 0,               // unlimited
		ConnectionTimeout:    120 * time.Second,
		EnableHealthCheck:    true,
		EnableReflection:     true,
		KeepAliveTime:        2 * time.Hour,
		KeepAliveTimeout:     20 * time.Second,
	}
}

// WithAddress sets the server address
func WithAddress(address string) Option {
	return func(o *Options) {
		o.Address = address
	}
}

// WithPort sets the server port (shorthand for ":port")
func WithPort(port int) Option {
	return func(o *Options) {
		o.Address = fmt.Sprintf(":%d", port)
	}
}

// WithTLS enables TLS with the given certificate and key files
func WithTLS(certFile, keyFile string) Option {
	return func(o *Options) {
		o.UseTLS = true
		o.CertFile = certFile
		o.KeyFile = keyFile
	}
}

// WithUnaryInterceptor adds a unary server interceptor
func WithUnaryInterceptor(interceptor grpc.UnaryServerInterceptor) Option {
	return func(o *Options) {
		o.UnaryInterceptors = append(o.UnaryInterceptors, interceptor)
	}
}

// WithStreamInterceptor adds a stream server interceptor
func WithStreamInterceptor(interceptor grpc.StreamServerInterceptor) Option {
	return func(o *Options) {
		o.StreamInterceptors = append(o.StreamInterceptors, interceptor)
	}
}

// WithServerOptions adds additional gRPC server options
func WithServerOptions(opts ...grpc.ServerOption) Option {
	return func(o *Options) {
		o.ServerOptions = append(o.ServerOptions, opts...)
	}
}

// WithConnectionTimeout sets the connection timeout
func WithConnectionTimeout(timeout time.Duration) Option {
	return func(o *Options) {
		o.ConnectionTimeout = timeout
	}
}

// WithMaxRecvMsgSize sets the max receive message size
func WithMaxRecvMsgSize(size int) Option {
	return func(o *Options) {
		o.MaxRecvMsgSize = size
	}
}

// WithMaxSendMsgSize sets the max send message size
func WithMaxSendMsgSize(size int) Option {
	return func(o *Options) {
		o.MaxSendMsgSize = size
	}
}

// WithMaxConcurrentStreams sets the max concurrent streams
func WithMaxConcurrentStreams(n uint32) Option {
	return func(o *Options) {
		o.MaxConcurrentStreams = n
	}
}

// WithHealthCheck enables or disables the health check service
func WithHealthCheck(enable bool) Option {
	return func(o *Options) {
		o.EnableHealthCheck = enable
	}
}

// WithReflection enables or disables the reflection service
func WithReflection(enable bool) Option {
	return func(o *Options) {
		o.EnableReflection = enable
	}
}

// WithKeepAlive sets keep alive parameters
func WithKeepAlive(time, timeout time.Duration) Option {
	return func(o *Options) {
		o.KeepAliveTime = time
		o.KeepAliveTimeout = timeout
	}
}

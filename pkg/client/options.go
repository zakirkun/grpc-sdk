package client

import (
	"time"

	"google.golang.org/grpc"
)

// Options holds configuration options for the gRPC client
type Options struct {
	// Timeout for establishing connection
	DialTimeout time.Duration

	// Timeout for requests
	RequestTimeout time.Duration

	// TLS configuration
	UseTLS   bool
	CertFile string
	KeyFile  string
	CAFile   string

	// Server name override for TLS
	ServerNameOverride string

	// Unary interceptors
	UnaryInterceptors []grpc.UnaryClientInterceptor

	// Stream interceptors
	StreamInterceptors []grpc.StreamClientInterceptor

	// Additional dial options
	DialOptions []grpc.DialOption

	// Keep alive parameters
	KeepAliveTime    time.Duration
	KeepAliveTimeout time.Duration

	// Max receive message size (in bytes)
	MaxRecvMsgSize int

	// Max send message size (in bytes)
	MaxSendMsgSize int
}

// Option is a function that configures Options
type Option func(*Options)

// DefaultOptions returns default options
func DefaultOptions() *Options {
	return &Options{
		DialTimeout:      10 * time.Second,
		RequestTimeout:   30 * time.Second,
		UseTLS:           false,
		KeepAliveTime:    10 * time.Second,
		KeepAliveTimeout: 3 * time.Second,
		MaxRecvMsgSize:   4 * 1024 * 1024, // 4MB
		MaxSendMsgSize:   4 * 1024 * 1024, // 4MB
	}
}

// WithDialTimeout sets the dial timeout
func WithDialTimeout(timeout time.Duration) Option {
	return func(o *Options) {
		o.DialTimeout = timeout
	}
}

// WithRequestTimeout sets the request timeout
func WithRequestTimeout(timeout time.Duration) Option {
	return func(o *Options) {
		o.RequestTimeout = timeout
	}
}

// WithTLS enables TLS with the given certificates
func WithTLS(certFile, keyFile, caFile string) Option {
	return func(o *Options) {
		o.UseTLS = true
		o.CertFile = certFile
		o.KeyFile = keyFile
		o.CAFile = caFile
	}
}

// WithServerNameOverride sets the server name override for TLS
func WithServerNameOverride(serverName string) Option {
	return func(o *Options) {
		o.ServerNameOverride = serverName
	}
}

// WithUnaryInterceptor adds a unary interceptor
func WithUnaryInterceptor(interceptor grpc.UnaryClientInterceptor) Option {
	return func(o *Options) {
		o.UnaryInterceptors = append(o.UnaryInterceptors, interceptor)
	}
}

// WithStreamInterceptor adds a stream interceptor
func WithStreamInterceptor(interceptor grpc.StreamClientInterceptor) Option {
	return func(o *Options) {
		o.StreamInterceptors = append(o.StreamInterceptors, interceptor)
	}
}

// WithDialOptions adds additional dial options
func WithDialOptions(opts ...grpc.DialOption) Option {
	return func(o *Options) {
		o.DialOptions = append(o.DialOptions, opts...)
	}
}

// WithKeepAlive sets keep alive parameters
func WithKeepAlive(time, timeout time.Duration) Option {
	return func(o *Options) {
		o.KeepAliveTime = time
		o.KeepAliveTimeout = timeout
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

package client

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
)

// Client represents a gRPC client wrapper
type Client struct {
	conn    *grpc.ClientConn
	options *Options
	target  string
}

// New creates a new gRPC client
func New(target string, opts ...Option) (*Client, error) {
	options := DefaultOptions()
	for _, opt := range opts {
		opt(options)
	}

	ctx, cancel := context.WithTimeout(context.Background(), options.DialTimeout)
	defer cancel()

	dialOpts, err := buildDialOptions(options)
	if err != nil {
		return nil, fmt.Errorf("failed to build dial options: %w", err)
	}

	conn, err := grpc.DialContext(ctx, target, dialOpts...)
	if err != nil {
		return nil, fmt.Errorf("failed to dial target %s: %w", target, err)
	}

	return &Client{
		conn:    conn,
		options: options,
		target:  target,
	}, nil
}

// Conn returns the underlying gRPC connection
func (c *Client) Conn() *grpc.ClientConn {
	return c.conn
}

// Close closes the gRPC connection
func (c *Client) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// Target returns the target address
func (c *Client) Target() string {
	return c.target
}

// Options returns the client options
func (c *Client) Options() *Options {
	return c.options
}

// buildDialOptions builds gRPC dial options from the client options
func buildDialOptions(opts *Options) ([]grpc.DialOption, error) {
	dialOpts := make([]grpc.DialOption, 0)

	// TLS configuration
	if opts.UseTLS {
		creds, err := loadTLSCredentials(opts)
		if err != nil {
			return nil, fmt.Errorf("failed to load TLS credentials: %w", err)
		}
		dialOpts = append(dialOpts, grpc.WithTransportCredentials(creds))
	} else {
		dialOpts = append(dialOpts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	}

	// Keep alive parameters
	kaParams := keepalive.ClientParameters{
		Time:                opts.KeepAliveTime,
		Timeout:             opts.KeepAliveTimeout,
		PermitWithoutStream: true,
	}
	dialOpts = append(dialOpts, grpc.WithKeepaliveParams(kaParams))

	// Message size limits
	dialOpts = append(dialOpts, grpc.WithDefaultCallOptions(
		grpc.MaxCallRecvMsgSize(opts.MaxRecvMsgSize),
		grpc.MaxCallSendMsgSize(opts.MaxSendMsgSize),
	))

	// Chain unary interceptors
	if len(opts.UnaryInterceptors) > 0 {
		dialOpts = append(dialOpts, grpc.WithChainUnaryInterceptor(opts.UnaryInterceptors...))
	}

	// Chain stream interceptors
	if len(opts.StreamInterceptors) > 0 {
		dialOpts = append(dialOpts, grpc.WithChainStreamInterceptor(opts.StreamInterceptors...))
	}

	// Additional dial options
	dialOpts = append(dialOpts, opts.DialOptions...)

	return dialOpts, nil
}

// loadTLSCredentials loads TLS credentials from certificate files
func loadTLSCredentials(opts *Options) (credentials.TransportCredentials, error) {
	// Load CA certificate
	caCert, err := os.ReadFile(opts.CAFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read CA certificate: %w", err)
	}

	certPool := x509.NewCertPool()
	if !certPool.AppendCertsFromPEM(caCert) {
		return nil, fmt.Errorf("failed to add CA certificate to pool")
	}

	// Load client certificate if provided
	var certificates []tls.Certificate
	if opts.CertFile != "" && opts.KeyFile != "" {
		cert, err := tls.LoadX509KeyPair(opts.CertFile, opts.KeyFile)
		if err != nil {
			return nil, fmt.Errorf("failed to load client certificate: %w", err)
		}
		certificates = append(certificates, cert)
	}

	config := &tls.Config{
		Certificates: certificates,
		RootCAs:      certPool,
		MinVersion:   tls.VersionTLS12,
	}

	if opts.ServerNameOverride != "" {
		config.ServerName = opts.ServerNameOverride
	}

	return credentials.NewTLS(config), nil
}

// NewContextWithTimeout creates a context with the configured request timeout
func (c *Client) NewContextWithTimeout(parent context.Context) (context.Context, context.CancelFunc) {
	if parent == nil {
		parent = context.Background()
	}
	return context.WithTimeout(parent, c.options.RequestTimeout)
}

// NewContextWithDeadline creates a context with a specific deadline
func (c *Client) NewContextWithDeadline(parent context.Context, deadline time.Time) (context.Context, context.CancelFunc) {
	if parent == nil {
		parent = context.Background()
	}
	return context.WithDeadline(parent, deadline)
}

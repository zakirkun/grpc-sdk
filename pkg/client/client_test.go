package client

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"
)

func TestNewContextWithTimeout(t *testing.T) {
	// Create a client with custom timeout
	opts := DefaultOptions()
	opts.RequestTimeout = 5 * time.Second

	client := &Client{
		options: opts,
	}

	// Test with nil parent
	ctx, cancel := client.NewContextWithTimeout(nil)
	defer cancel()

	assert.NotNil(t, ctx)

	// Check if timeout is set correctly
	deadline, ok := ctx.Deadline()
	assert.True(t, ok)
	assert.WithinDuration(t, time.Now().Add(5*time.Second), deadline, 100*time.Millisecond)
}

func TestNewContextWithDeadline(t *testing.T) {
	opts := DefaultOptions()
	client := &Client{
		options: opts,
	}

	// Set a specific deadline
	specificDeadline := time.Now().Add(10 * time.Second)
	ctx, cancel := client.NewContextWithDeadline(nil, specificDeadline)
	defer cancel()

	assert.NotNil(t, ctx)

	// Verify the deadline
	deadline, ok := ctx.Deadline()
	assert.True(t, ok)
	assert.Equal(t, specificDeadline, deadline)
}

func TestTargetAndOptions(t *testing.T) {
	opts := DefaultOptions()
	client := &Client{
		target:  "localhost:50051",
		options: opts,
	}

	assert.Equal(t, "localhost:50051", client.Target())
	assert.Equal(t, opts, client.Options())
}

func TestBuildDialOptions(t *testing.T) {
	tests := []struct {
		name    string
		opts    *Options
		wantErr bool
	}{
		{
			name:    "default options without TLS",
			opts:    DefaultOptions(),
			wantErr: false,
		},
		{
			name: "custom message sizes",
			opts: &Options{
				UseTLS:           false,
				MaxRecvMsgSize:   10 * 1024 * 1024,
				MaxSendMsgSize:   10 * 1024 * 1024,
				KeepAliveTime:    30 * time.Second,
				KeepAliveTimeout: 10 * time.Second,
			},
			wantErr: false,
		},
		{
			name: "with interceptors",
			opts: &Options{
				UseTLS: false,
				UnaryInterceptors: []grpc.UnaryClientInterceptor{
					func(ctx context.Context, method string, req, reply interface{},
						cc *grpc.ClientConn, invoker grpc.UnaryInvoker,
						callOpts ...grpc.CallOption) error {
						return nil
					},
				},
				KeepAliveTime:    10 * time.Second,
				KeepAliveTimeout: 3 * time.Second,
				MaxRecvMsgSize:   4 * 1024 * 1024,
				MaxSendMsgSize:   4 * 1024 * 1024,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dialOpts, err := buildDialOptions(tt.opts)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, dialOpts)
			}
		})
	}
}

func TestClientClose(t *testing.T) {
	// Test closing a client with nil connection
	client := &Client{
		conn: nil,
	}

	err := client.Close()
	assert.NoError(t, err)
}

func TestNewContextWithTimeoutWithParentContext(t *testing.T) {
	opts := DefaultOptions()
	opts.RequestTimeout = 3 * time.Second

	client := &Client{
		options: opts,
	}

	// Create a parent context with a value
	parentCtx := context.WithValue(context.Background(), "key", "value")

	// Create child context with timeout
	ctx, cancel := client.NewContextWithTimeout(parentCtx)
	defer cancel()

	// Verify that the value is inherited
	assert.Equal(t, "value", ctx.Value("key"))

	// Verify timeout is set
	deadline, ok := ctx.Deadline()
	assert.True(t, ok)
	assert.WithinDuration(t, time.Now().Add(3*time.Second), deadline, 100*time.Millisecond)
}

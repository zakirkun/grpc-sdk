package client

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"
)

func TestDefaultOptions(t *testing.T) {
	opts := DefaultOptions()

	assert.NotNil(t, opts)
	assert.Equal(t, 10*time.Second, opts.DialTimeout)
	assert.Equal(t, 30*time.Second, opts.RequestTimeout)
	assert.False(t, opts.UseTLS)
	assert.Equal(t, 10*time.Second, opts.KeepAliveTime)
	assert.Equal(t, 3*time.Second, opts.KeepAliveTimeout)
	assert.Equal(t, 4*1024*1024, opts.MaxRecvMsgSize)
	assert.Equal(t, 4*1024*1024, opts.MaxSendMsgSize)
}

func TestWithDialTimeout(t *testing.T) {
	opts := DefaultOptions()
	WithDialTimeout(15 * time.Second)(opts)

	assert.Equal(t, 15*time.Second, opts.DialTimeout)
}

func TestWithRequestTimeout(t *testing.T) {
	opts := DefaultOptions()
	WithRequestTimeout(60 * time.Second)(opts)

	assert.Equal(t, 60*time.Second, opts.RequestTimeout)
}

func TestWithTLS(t *testing.T) {
	opts := DefaultOptions()
	WithTLS("cert.pem", "key.pem", "ca.pem")(opts)

	assert.True(t, opts.UseTLS)
	assert.Equal(t, "cert.pem", opts.CertFile)
	assert.Equal(t, "key.pem", opts.KeyFile)
	assert.Equal(t, "ca.pem", opts.CAFile)
}

func TestWithServerNameOverride(t *testing.T) {
	opts := DefaultOptions()
	WithServerNameOverride("example.com")(opts)

	assert.Equal(t, "example.com", opts.ServerNameOverride)
}

func TestWithUnaryInterceptor(t *testing.T) {
	opts := DefaultOptions()

	testInterceptor := func(ctx context.Context, method string, req, reply interface{},
		cc *grpc.ClientConn, invoker grpc.UnaryInvoker,
		callOpts ...grpc.CallOption) error {
		return nil
	}

	WithUnaryInterceptor(testInterceptor)(opts)

	assert.Len(t, opts.UnaryInterceptors, 1)
}

func TestWithStreamInterceptor(t *testing.T) {
	opts := DefaultOptions()

	testInterceptor := func(ctx context.Context, desc *grpc.StreamDesc,
		cc *grpc.ClientConn, method string, streamer grpc.Streamer,
		callOpts ...grpc.CallOption) (grpc.ClientStream, error) {
		return nil, nil
	}

	WithStreamInterceptor(testInterceptor)(opts)

	assert.Len(t, opts.StreamInterceptors, 1)
}

func TestWithKeepAlive(t *testing.T) {
	opts := DefaultOptions()
	WithKeepAlive(30*time.Second, 15*time.Second)(opts)

	assert.Equal(t, 30*time.Second, opts.KeepAliveTime)
	assert.Equal(t, 15*time.Second, opts.KeepAliveTimeout)
}

func TestWithMaxRecvMsgSize(t *testing.T) {
	opts := DefaultOptions()
	WithMaxRecvMsgSize(10 * 1024 * 1024)(opts)

	assert.Equal(t, 10*1024*1024, opts.MaxRecvMsgSize)
}

func TestWithMaxSendMsgSize(t *testing.T) {
	opts := DefaultOptions()
	WithMaxSendMsgSize(10 * 1024 * 1024)(opts)

	assert.Equal(t, 10*1024*1024, opts.MaxSendMsgSize)
}

func TestMultipleOptions(t *testing.T) {
	opts := DefaultOptions()

	// Apply multiple options
	WithDialTimeout(20 * time.Second)(opts)
	WithRequestTimeout(45 * time.Second)(opts)
	WithMaxRecvMsgSize(8 * 1024 * 1024)(opts)
	WithTLS("cert.pem", "key.pem", "ca.pem")(opts)

	assert.Equal(t, 20*time.Second, opts.DialTimeout)
	assert.Equal(t, 45*time.Second, opts.RequestTimeout)
	assert.Equal(t, 8*1024*1024, opts.MaxRecvMsgSize)
	assert.True(t, opts.UseTLS)
}

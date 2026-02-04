package interceptor

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"
)

func TestLoggingInterceptor(t *testing.T) {
	interceptor := LoggingInterceptor()
	assert.NotNil(t, interceptor)

	// Mock invoker
	invokerCalled := false
	invoker := func(ctx context.Context, method string, req, reply interface{},
		cc *grpc.ClientConn, opts ...grpc.CallOption) error {
		invokerCalled = true
		return nil
	}

	err := interceptor(
		context.Background(),
		"/test.Service/Method",
		&struct{}{},
		&struct{}{},
		nil,
		invoker,
	)

	assert.NoError(t, err)
	assert.True(t, invokerCalled)
}

func TestCustomLoggingInterceptor(t *testing.T) {
	logger := &SimpleLogger{}
	interceptor := CustomLoggingInterceptor(logger)
	assert.NotNil(t, interceptor)

	invokerCalled := false
	invoker := func(ctx context.Context, method string, req, reply interface{},
		cc *grpc.ClientConn, opts ...grpc.CallOption) error {
		invokerCalled = true
		return nil
	}

	err := interceptor(
		context.Background(),
		"/test.Service/Method",
		&struct{}{},
		&struct{}{},
		nil,
		invoker,
	)

	assert.NoError(t, err)
	assert.True(t, invokerCalled)
}

func TestStructuredLoggingInterceptor(t *testing.T) {
	interceptor := StructuredLoggingInterceptor()
	assert.NotNil(t, interceptor)

	// Create context with request ID
	ctx := context.WithValue(context.Background(), "request_id", "test-123")

	invokerCalled := false
	invoker := func(ctx context.Context, method string, req, reply interface{},
		cc *grpc.ClientConn, opts ...grpc.CallOption) error {
		invokerCalled = true
		return nil
	}

	err := interceptor(
		ctx,
		"/test.Service/Method",
		&struct{}{},
		&struct{}{},
		nil,
		invoker,
	)

	assert.NoError(t, err)
	assert.True(t, invokerCalled)
}

func TestSimpleLogger(t *testing.T) {
	logger := &SimpleLogger{}

	// These shouldn't panic
	logger.InfoF("Test info: %s", "message")
	logger.ErrorF("Test error: %s", "message")
}

func TestNoOpLogger(t *testing.T) {
	logger := &NoOpLogger{}

	// These shouldn't panic and should do nothing
	logger.InfoF("Test info: %s", "message")
	logger.ErrorF("Test error: %s", "message")
}

func TestStreamLoggingInterceptor(t *testing.T) {
	interceptor := StreamLoggingInterceptor()
	assert.NotNil(t, interceptor)

	// Note: Full testing of stream interceptors requires more complex mocking
	// This is a basic test to ensure the interceptor can be created
}

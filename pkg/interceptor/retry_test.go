package interceptor

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestDefaultRetryPolicy(t *testing.T) {
	policy := DefaultRetryPolicy()

	assert.Equal(t, uint(3), policy.MaxAttempts)
	assert.Equal(t, 100*time.Millisecond, policy.InitialBackoff)
	assert.Equal(t, 5*time.Second, policy.MaxBackoff)
	assert.Equal(t, 2.0, policy.BackoffMultiplier)
	assert.Contains(t, policy.RetryableStatusCodes, codes.Unavailable)
	assert.Contains(t, policy.RetryableStatusCodes, codes.DeadlineExceeded)
}

func TestIsRetryable(t *testing.T) {
	retryableCodes := []codes.Code{
		codes.Unavailable,
		codes.DeadlineExceeded,
		codes.ResourceExhausted,
	}

	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "nil error",
			err:  nil,
			want: false,
		},
		{
			name: "retryable unavailable",
			err:  status.Error(codes.Unavailable, "service unavailable"),
			want: true,
		},
		{
			name: "retryable deadline exceeded",
			err:  status.Error(codes.DeadlineExceeded, "deadline exceeded"),
			want: true,
		},
		{
			name: "non-retryable not found",
			err:  status.Error(codes.NotFound, "not found"),
			want: false,
		},
		{
			name: "non-retryable invalid argument",
			err:  status.Error(codes.InvalidArgument, "invalid"),
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isRetryable(tt.err, retryableCodes)
			assert.Equal(t, tt.want, result)
		})
	}
}

func TestRetryInterceptorSuccess(t *testing.T) {
	policy := &RetryPolicy{
		MaxAttempts:          3,
		InitialBackoff:       10 * time.Millisecond,
		MaxBackoff:           100 * time.Millisecond,
		BackoffMultiplier:    2.0,
		RetryableStatusCodes: []codes.Code{codes.Unavailable},
	}

	interceptor := RetryInterceptor(policy)

	// Mock invoker that succeeds
	invoker := func(ctx context.Context, method string, req, reply interface{},
		cc *grpc.ClientConn, opts ...grpc.CallOption) error {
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
}

func TestRetryInterceptorNonRetryableError(t *testing.T) {
	policy := &RetryPolicy{
		MaxAttempts:          3,
		InitialBackoff:       10 * time.Millisecond,
		MaxBackoff:           100 * time.Millisecond,
		BackoffMultiplier:    2.0,
		RetryableStatusCodes: []codes.Code{codes.Unavailable},
	}

	interceptor := RetryInterceptor(policy)

	// Mock invoker that returns a non-retryable error
	invoker := func(ctx context.Context, method string, req, reply interface{},
		cc *grpc.ClientConn, opts ...grpc.CallOption) error {
		return status.Error(codes.NotFound, "not found")
	}

	err := interceptor(
		context.Background(),
		"/test.Service/Method",
		&struct{}{},
		&struct{}{},
		nil,
		invoker,
	)

	// Should return immediately without retries
	assert.Error(t, err)
	assert.Equal(t, codes.NotFound, status.Code(err))
}

func TestRetryInterceptorRetryableError(t *testing.T) {
	policy := &RetryPolicy{
		MaxAttempts:          3,
		InitialBackoff:       10 * time.Millisecond,
		MaxBackoff:           100 * time.Millisecond,
		BackoffMultiplier:    2.0,
		RetryableStatusCodes: []codes.Code{codes.Unavailable},
	}

	interceptor := RetryInterceptor(policy)

	attemptCount := 0

	// Mock invoker that fails twice then succeeds
	invoker := func(ctx context.Context, method string, req, reply interface{},
		cc *grpc.ClientConn, opts ...grpc.CallOption) error {
		attemptCount++
		if attemptCount < 3 {
			return status.Error(codes.Unavailable, "service unavailable")
		}
		return nil
	}

	start := time.Now()
	err := interceptor(
		context.Background(),
		"/test.Service/Method",
		&struct{}{},
		&struct{}{},
		nil,
		invoker,
	)
	duration := time.Since(start)

	assert.NoError(t, err)
	assert.Equal(t, 3, attemptCount)
	// Should have some delay from retries (at least first backoff)
	assert.Greater(t, duration, 10*time.Millisecond)
}

func TestRetryInterceptorMaxAttempts(t *testing.T) {
	policy := &RetryPolicy{
		MaxAttempts:          3,
		InitialBackoff:       5 * time.Millisecond,
		MaxBackoff:           50 * time.Millisecond,
		BackoffMultiplier:    2.0,
		RetryableStatusCodes: []codes.Code{codes.Unavailable},
	}

	interceptor := RetryInterceptor(policy)

	attemptCount := 0

	// Mock invoker that always fails
	invoker := func(ctx context.Context, method string, req, reply interface{},
		cc *grpc.ClientConn, opts ...grpc.CallOption) error {
		attemptCount++
		return status.Error(codes.Unavailable, "service unavailable")
	}

	err := interceptor(
		context.Background(),
		"/test.Service/Method",
		&struct{}{},
		&struct{}{},
		nil,
		invoker,
	)

	assert.Error(t, err)
	assert.Equal(t, 3, attemptCount) // Should try exactly MaxAttempts times
	assert.Equal(t, codes.Unavailable, status.Code(err))
}

func TestRetryInterceptorContextCancellation(t *testing.T) {
	policy := &RetryPolicy{
		MaxAttempts:          5,
		InitialBackoff:       100 * time.Millisecond,
		MaxBackoff:           1 * time.Second,
		BackoffMultiplier:    2.0,
		RetryableStatusCodes: []codes.Code{codes.Unavailable},
	}

	interceptor := RetryInterceptor(policy)

	// Create a context that we'll cancel
	ctx, cancel := context.WithCancel(context.Background())

	attemptCount := 0

	// Mock invoker that always fails
	invoker := func(ctx context.Context, method string, req, reply interface{},
		cc *grpc.ClientConn, opts ...grpc.CallOption) error {
		attemptCount++
		if attemptCount == 2 {
			// Cancel context after second attempt
			cancel()
		}
		return status.Error(codes.Unavailable, "service unavailable")
	}

	err := interceptor(
		ctx,
		"/test.Service/Method",
		&struct{}{},
		&struct{}{},
		nil,
		invoker,
	)

	assert.Error(t, err)
	// Should stop retrying when context is cancelled
	assert.Less(t, attemptCount, 5)
}

func TestWithRetryPolicy(t *testing.T) {
	interceptor := WithRetryPolicy(
		5,
		50*time.Millisecond,
		2*time.Second,
		3.0,
		codes.Unavailable,
		codes.DeadlineExceeded,
	)

	assert.NotNil(t, interceptor)

	// Test that it works
	invoker := func(ctx context.Context, method string, req, reply interface{},
		cc *grpc.ClientConn, opts ...grpc.CallOption) error {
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
}

func TestRetryInterceptorNilPolicy(t *testing.T) {
	// Should use default policy when nil is passed
	interceptor := RetryInterceptor(nil)
	assert.NotNil(t, interceptor)

	invoker := func(ctx context.Context, method string, req, reply interface{},
		cc *grpc.ClientConn, opts ...grpc.CallOption) error {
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
}

package interceptor

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// RetryPolicy defines the retry policy for failed requests
type RetryPolicy struct {
	// MaxAttempts is the maximum number of attempts (including the initial request)
	MaxAttempts uint

	// InitialBackoff is the initial backoff duration
	InitialBackoff time.Duration

	// MaxBackoff is the maximum backoff duration
	MaxBackoff time.Duration

	// BackoffMultiplier is the backoff multiplier
	BackoffMultiplier float64

	// RetryableStatusCodes are the status codes that should trigger a retry
	RetryableStatusCodes []codes.Code
}

// DefaultRetryPolicy returns a default retry policy
func DefaultRetryPolicy() *RetryPolicy {
	return &RetryPolicy{
		MaxAttempts:       3,
		InitialBackoff:    100 * time.Millisecond,
		MaxBackoff:        5 * time.Second,
		BackoffMultiplier: 2.0,
		RetryableStatusCodes: []codes.Code{
			codes.Unavailable,
			codes.DeadlineExceeded,
			codes.ResourceExhausted,
			codes.Aborted,
		},
	}
}

// RetryInterceptor creates a unary client interceptor with retry logic
func RetryInterceptor(policy *RetryPolicy) grpc.UnaryClientInterceptor {
	if policy == nil {
		policy = DefaultRetryPolicy()
	}

	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		var lastErr error
		backoff := policy.InitialBackoff

		for attempt := uint(1); attempt <= policy.MaxAttempts; attempt++ {
			// Check if context is already cancelled or deadline exceeded
			if ctx.Err() != nil {
				return ctx.Err()
			}

			// Invoke the RPC
			lastErr = invoker(ctx, method, req, reply, cc, opts...)

			// If no error, return immediately
			if lastErr == nil {
				return nil
			}

			// Check if the error is retryable
			if !isRetryable(lastErr, policy.RetryableStatusCodes) {
				return lastErr
			}

			// If this was the last attempt, return the error
			if attempt == policy.MaxAttempts {
				return lastErr
			}

			// Wait before retrying
			select {
			case <-time.After(backoff):
				// Calculate next backoff
				backoff = time.Duration(float64(backoff) * policy.BackoffMultiplier)
				if backoff > policy.MaxBackoff {
					backoff = policy.MaxBackoff
				}
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		return lastErr
	}
}

// isRetryable checks if the error should trigger a retry
func isRetryable(err error, retryableCodes []codes.Code) bool {
	if err == nil {
		return false
	}

	st, ok := status.FromError(err)
	if !ok {
		return false
	}

	code := st.Code()
	for _, retryableCode := range retryableCodes {
		if code == retryableCode {
			return true
		}
	}

	return false
}

// RetryStreamInterceptor creates a stream client interceptor with retry logic
// Note: Stream retries are more complex and typically handled at the application level
// This is a simplified implementation for demo purposes
func RetryStreamInterceptor(policy *RetryPolicy) grpc.StreamClientInterceptor {
	if policy == nil {
		policy = DefaultRetryPolicy()
	}

	return func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, streamer grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
		var lastErr error
		backoff := policy.InitialBackoff

		for attempt := uint(1); attempt <= policy.MaxAttempts; attempt++ {
			// Check if context is already cancelled or deadline exceeded
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}

			// Create the stream
			stream, err := streamer(ctx, desc, cc, method, opts...)

			// If no error, return the stream
			if err == nil {
				return stream, nil
			}

			lastErr = err

			// Check if the error is retryable
			if !isRetryable(err, policy.RetryableStatusCodes) {
				return nil, err
			}

			// If this was the last attempt, return the error
			if attempt == policy.MaxAttempts {
				return nil, err
			}

			// Wait before retrying
			select {
			case <-time.After(backoff):
				// Calculate next backoff
				backoff = time.Duration(float64(backoff) * policy.BackoffMultiplier)
				if backoff > policy.MaxBackoff {
					backoff = policy.MaxBackoff
				}
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}

		return nil, lastErr
	}
}

// WithRetryPolicy is a helper to create a retry interceptor with custom policy
func WithRetryPolicy(maxAttempts uint, initialBackoff, maxBackoff time.Duration, backoffMultiplier float64, retryableCodes ...codes.Code) grpc.UnaryClientInterceptor {
	policy := &RetryPolicy{
		MaxAttempts:          maxAttempts,
		InitialBackoff:       initialBackoff,
		MaxBackoff:           maxBackoff,
		BackoffMultiplier:    backoffMultiplier,
		RetryableStatusCodes: retryableCodes,
	}
	return RetryInterceptor(policy)
}

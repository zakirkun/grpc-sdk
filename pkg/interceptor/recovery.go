package interceptor

import (
	"context"
	"fmt"
	"log"
	"runtime/debug"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// RecoveryInterceptor creates a unary server interceptor for panic recovery
func RecoveryInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp interface{}, err error) {
		defer func() {
			if r := recover(); r != nil {
				// Log the panic
				log.Printf("[PANIC] %s: %v\n%s", info.FullMethod, r, string(debug.Stack()))

				// Return internal error
				err = status.Errorf(codes.Internal, "internal server error: %v", r)
			}
		}()

		return handler(ctx, req)
	}
}

// RecoveryStreamInterceptor creates a stream server interceptor for panic recovery
func RecoveryStreamInterceptor() grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) (err error) {
		defer func() {
			if r := recover(); r != nil {
				// Log the panic
				log.Printf("[PANIC] %s: %v\n%s", info.FullMethod, r, string(debug.Stack()))

				// Return internal error
				err = status.Errorf(codes.Internal, "internal server error: %v", r)
			}
		}()

		return handler(srv, ss)
	}
}

// CustomRecoveryHandler is a function type for custom panic recovery handling
type CustomRecoveryHandler func(p interface{}) error

// RecoveryWithHandler creates a unary server interceptor with custom recovery handling
func RecoveryWithHandler(handler CustomRecoveryHandler) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (resp interface{}, err error) {
		defer func() {
			if r := recover(); r != nil {
				// Log the panic
				log.Printf("[PANIC] %s: %v\n%s", info.FullMethod, r, string(debug.Stack()))

				// Use custom handler
				err = handler(r)
			}
		}()

		return h(ctx, req)
	}
}

// DefaultRecoveryHandler is a default implementation of CustomRecoveryHandler
func DefaultRecoveryHandler(p interface{}) error {
	return status.Errorf(codes.Internal, "%v", p)
}

// LoggingRecoveryHandler logs the panic and returns an internal error
func LoggingRecoveryHandler(logger CustomServerLogger) CustomRecoveryHandler {
	return func(p interface{}) error {
		logger.ErrorF("Panic recovered: %v\n%s", p, string(debug.Stack()))
		return status.Errorf(codes.Internal, "internal server error")
	}
}

// RecoveryInterceptorWithOptions creates a recovery interceptor with custom options
type RecoveryOptions struct {
	// Handler is called when a panic is recovered
	Handler CustomRecoveryHandler

	// Logger is used for logging panics
	Logger CustomServerLogger

	// IncludeStack determines whether to include stack trace in error
	IncludeStack bool
}

// RecoveryInterceptorWithOpts creates a unary server interceptor with custom options
func RecoveryInterceptorWithOpts(opts RecoveryOptions) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp interface{}, err error) {
		defer func() {
			if r := recover(); r != nil {
				stack := string(debug.Stack())

				// Log using custom logger if provided
				if opts.Logger != nil {
					opts.Logger.ErrorF("[PANIC] %s: %v\n%s", info.FullMethod, r, stack)
				} else {
					log.Printf("[PANIC] %s: %v\n%s", info.FullMethod, r, stack)
				}

				// Use custom handler if provided
				if opts.Handler != nil {
					err = opts.Handler(r)
				} else {
					if opts.IncludeStack {
						err = status.Errorf(codes.Internal, "panic: %v\n%s", r, stack)
					} else {
						err = status.Errorf(codes.Internal, "internal server error: %v", r)
					}
				}
			}
		}()

		return handler(ctx, req)
	}
}

// PanicOnPurpose is a helper function for testing panic recovery
func PanicOnPurpose(message string) {
	panic(fmt.Sprintf("intentional panic: %s", message))
}

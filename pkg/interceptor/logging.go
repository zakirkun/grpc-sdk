package interceptor

import (
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
)

// LoggingInterceptor creates a unary client interceptor for logging
func LoggingInterceptor() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		start := time.Now()

		log.Printf("[gRPC Client] --> %s Request: %+v", method, req)

		err := invoker(ctx, method, req, reply, cc, opts...)

		duration := time.Since(start)

		if err != nil {
			log.Printf("[gRPC Client] <-- %s Error: %v (Duration: %v)", method, err, duration)
		} else {
			log.Printf("[gRPC Client] <-- %s Response: %+v (Duration: %v)", method, reply, duration)
		}

		return err
	}
}

// StreamLoggingInterceptor creates a stream client interceptor for logging
func StreamLoggingInterceptor() grpc.StreamClientInterceptor {
	return func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, streamer grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
		start := time.Now()

		log.Printf("[gRPC Client Stream] --> %s Started", method)

		clientStream, err := streamer(ctx, desc, cc, method, opts...)

		if err != nil {
			duration := time.Since(start)
			log.Printf("[gRPC Client Stream] <-- %s Error: %v (Duration: %v)", method, err, duration)
			return nil, err
		}

		return &loggingClientStream{
			ClientStream: clientStream,
			method:       method,
			startTime:    start,
		}, nil
	}
}

type loggingClientStream struct {
	grpc.ClientStream
	method    string
	startTime time.Time
}

func (s *loggingClientStream) SendMsg(m interface{}) error {
	log.Printf("[gRPC Client Stream] --> %s Send: %+v", s.method, m)
	return s.ClientStream.SendMsg(m)
}

func (s *loggingClientStream) RecvMsg(m interface{}) error {
	err := s.ClientStream.RecvMsg(m)
	if err != nil {
		log.Printf("[gRPC Client Stream] <-- %s Recv Error: %v", s.method, err)
	} else {
		log.Printf("[gRPC Client Stream] <-- %s Recv: %+v", s.method, m)
	}
	return err
}

func (s *loggingClientStream) CloseSend() error {
	duration := time.Since(s.startTime)
	log.Printf("[gRPC Client Stream] <-- %s Closed (Duration: %v)", s.method, duration)
	return s.ClientStream.CloseSend()
}

// CustomLogger interface for custom logging implementations
type CustomLogger interface {
	InfoF(format string, args ...interface{})
	ErrorF(format string, args ...interface{})
}

// CustomLoggingInterceptor creates a unary client interceptor with a custom logger
func CustomLoggingInterceptor(logger CustomLogger) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		start := time.Now()

		logger.InfoF("[gRPC Client] --> %s Request: %+v", method, req)

		err := invoker(ctx, method, req, reply, cc, opts...)

		duration := time.Since(start)

		if err != nil {
			logger.ErrorF("[gRPC Client] <-- %s Error: %v (Duration: %v)", method, err, duration)
		} else {
			logger.InfoF("[gRPC Client] <-- %s Response: %+v (Duration: %v)", method, reply, duration)
		}

		return err
	}
}

// SimpleLogger is a simple implementation of CustomLogger
type SimpleLogger struct{}

// InfoF logs info messages
func (l *SimpleLogger) InfoF(format string, args ...interface{}) {
	log.Printf("[INFO] "+format, args...)
}

// ErrorF logs error messages
func (l *SimpleLogger) ErrorF(format string, args ...interface{}) {
	log.Printf("[ERROR] "+format, args...)
}

// NoOpLogger is a no-op implementation of CustomLogger
type NoOpLogger struct{}

// InfoF does nothing
func (l *NoOpLogger) InfoF(format string, args ...interface{}) {}

// ErrorF does nothing
func (l *NoOpLogger) ErrorF(format string, args ...interface{}) {}

// Example of a structured logging interceptor with context values
func StructuredLoggingInterceptor() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		start := time.Now()

		// Example: extract request ID from context if available
		requestID := "unknown"
		if id := ctx.Value("request_id"); id != nil {
			requestID = fmt.Sprintf("%v", id)
		}

		log.Printf("[RequestID: %s] Method: %s | Request: %+v", requestID, method, req)

		err := invoker(ctx, method, req, reply, cc, opts...)

		duration := time.Since(start)

		if err != nil {
			log.Printf("[RequestID: %s] Method: %s | Error: %v | Duration: %v", requestID, method, err, duration)
		} else {
			log.Printf("[RequestID: %s] Method: %s | Success | Duration: %v", requestID, method, duration)
		}

		return err
	}
}

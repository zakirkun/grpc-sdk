package interceptor

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
)

// ServerLoggingInterceptor creates a unary server interceptor for logging
func ServerLoggingInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()

		log.Printf("[gRPC Server] --> %s Request: %+v", info.FullMethod, req)

		resp, err := handler(ctx, req)

		duration := time.Since(start)

		if err != nil {
			log.Printf("[gRPC Server] <-- %s Error: %v (Duration: %v)", info.FullMethod, err, duration)
		} else {
			log.Printf("[gRPC Server] <-- %s Response: %+v (Duration: %v)", info.FullMethod, resp, duration)
		}

		return resp, err
	}
}

// ServerStreamLoggingInterceptor creates a stream server interceptor for logging
func ServerStreamLoggingInterceptor() grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		start := time.Now()

		log.Printf("[gRPC Server Stream] --> %s Started", info.FullMethod)

		err := handler(srv, &loggingServerStream{
			ServerStream: ss,
			method:       info.FullMethod,
		})

		duration := time.Since(start)

		if err != nil {
			log.Printf("[gRPC Server Stream] <-- %s Error: %v (Duration: %v)", info.FullMethod, err, duration)
		} else {
			log.Printf("[gRPC Server Stream] <-- %s Completed (Duration: %v)", info.FullMethod, duration)
		}

		return err
	}
}

type loggingServerStream struct {
	grpc.ServerStream
	method string
}

func (s *loggingServerStream) SendMsg(m interface{}) error {
	log.Printf("[gRPC Server Stream] <-- %s Send: %+v", s.method, m)
	return s.ServerStream.SendMsg(m)
}

func (s *loggingServerStream) RecvMsg(m interface{}) error {
	err := s.ServerStream.RecvMsg(m)
	if err != nil {
		log.Printf("[gRPC Server Stream] --> %s Recv Error: %v", s.method, err)
	} else {
		log.Printf("[gRPC Server Stream] --> %s Recv: %+v", s.method, m)
	}
	return err
}

// CustomServerLogger interface for custom logging implementations
type CustomServerLogger interface {
	InfoF(format string, args ...interface{})
	ErrorF(format string, args ...interface{})
}

// CustomServerLoggingInterceptor creates a unary server interceptor with a custom logger
func CustomServerLoggingInterceptor(logger CustomServerLogger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()

		logger.InfoF("[gRPC Server] --> %s Request: %+v", info.FullMethod, req)

		resp, err := handler(ctx, req)

		duration := time.Since(start)

		if err != nil {
			logger.ErrorF("[gRPC Server] <-- %s Error: %v (Duration: %v)", info.FullMethod, err, duration)
		} else {
			logger.InfoF("[gRPC Server] <-- %s Response: %+v (Duration: %v)", info.FullMethod, resp, duration)
		}

		return resp, err
	}
}

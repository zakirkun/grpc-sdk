package interceptor

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// AuthFunc is a function type for authentication validation
type AuthFunc func(ctx context.Context, token string) (context.Context, error)

// BearerAuthInterceptor creates a unary server interceptor for Bearer token authentication
func BearerAuthInterceptor(authFunc AuthFunc) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		// Extract metadata from context
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}

		// Get authorization header
		values := md.Get("authorization")
		if len(values) == 0 {
			return nil, status.Error(codes.Unauthenticated, "missing authorization header")
		}

		token := values[0]

		// Remove "Bearer " prefix if present
		if len(token) > 7 && token[:7] == "Bearer " {
			token = token[7:]
		}

		// Validate token using provided auth function
		newCtx, err := authFunc(ctx, token)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, err.Error())
		}

		// Call handler with authenticated context
		return handler(newCtx, req)
	}
}

// BearerAuthStreamInterceptor creates a stream server interceptor for Bearer token authentication
func BearerAuthStreamInterceptor(authFunc AuthFunc) grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		ctx := ss.Context()

		// Extract metadata from context
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return status.Error(codes.Unauthenticated, "missing metadata")
		}

		// Get authorization header
		values := md.Get("authorization")
		if len(values) == 0 {
			return status.Error(codes.Unauthenticated, "missing authorization header")
		}

		token := values[0]

		// Remove "Bearer " prefix if present
		if len(token) > 7 && token[:7] == "Bearer " {
			token = token[7:]
		}

		// Validate token using provided auth function
		newCtx, err := authFunc(ctx, token)
		if err != nil {
			return status.Error(codes.Unauthenticated, err.Error())
		}

		// Create new stream with authenticated context
		wrapped := &authServerStream{
			ServerStream: ss,
			ctx:          newCtx,
		}

		return handler(srv, wrapped)
	}
}

type authServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (s *authServerStream) Context() context.Context {
	return s.ctx
}

// APIKeyAuthInterceptor creates a unary server interceptor for API key authentication
func APIKeyAuthInterceptor(authFunc AuthFunc, headerName string) grpc.UnaryServerInterceptor {
	if headerName == "" {
		headerName = "x-api-key"
	}

	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		// Extract metadata from context
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}

		// Get API key header
		values := md.Get(headerName)
		if len(values) == 0 {
			return nil, status.Errorf(codes.Unauthenticated, "missing %s header", headerName)
		}

		apiKey := values[0]

		// Validate API key using provided auth function
		newCtx, err := authFunc(ctx, apiKey)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, err.Error())
		}

		// Call handler with authenticated context
		return handler(newCtx, req)
	}
}

// OptionalAuthInterceptor creates an interceptor that allows both authenticated and unauthenticated requests
// The authFunc should add user information to context if token is valid
func OptionalAuthInterceptor(authFunc AuthFunc) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		// Try to extract metadata
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			// No metadata, proceed without authentication
			return handler(ctx, req)
		}

		// Try to get authorization header
		values := md.Get("authorization")
		if len(values) == 0 {
			// No authorization header, proceed without authentication
			return handler(ctx, req)
		}

		token := values[0]

		// Remove "Bearer " prefix if present
		if len(token) > 7 && token[:7] == "Bearer " {
			token = token[7:]
		}

		// Try to validate token
		newCtx, err := authFunc(ctx, token)
		if err != nil {
			// Invalid token, proceed without authentication
			// (Don't return error for optional auth)
			return handler(ctx, req)
		}

		// Valid token, proceed with authenticated context
		return handler(newCtx, req)
	}
}

// MethodAuthInterceptor creates an interceptor that only applies auth to specific methods
type MethodAuthConfig struct {
	// Methods that require authentication (e.g., "/user.v1.UserService/DeleteUser")
	RequireAuth []string

	// Auth function to validate tokens
	AuthFunc AuthFunc
}

// MethodAuthInterceptor creates a method-specific auth interceptor
func MethodAuthInterceptor(config MethodAuthConfig) grpc.UnaryServerInterceptor {
	requireAuthMap := make(map[string]bool)
	for _, method := range config.RequireAuth {
		requireAuthMap[method] = true
	}

	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		// Check if this method requires auth
		if !requireAuthMap[info.FullMethod] {
			// No auth required, proceed
			return handler(ctx, req)
		}

		// Auth required, extract and validate token
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}

		values := md.Get("authorization")
		if len(values) == 0 {
			return nil, status.Error(codes.Unauthenticated, "missing authorization header")
		}

		token := values[0]
		if len(token) > 7 && token[:7] == "Bearer " {
			token = token[7:]
		}

		newCtx, err := config.AuthFunc(ctx, token)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, err.Error())
		}

		return handler(newCtx, req)
	}
}

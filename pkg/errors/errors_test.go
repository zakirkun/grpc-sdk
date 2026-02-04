package errors

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestNewSDKError(t *testing.T) {
	tests := []struct {
		name    string
		code    codes.Code
		message string
		err     error
		want    string
	}{
		{
			name:    "error without underlying error",
			code:    codes.NotFound,
			message: "resource not found",
			err:     nil,
			want:    "[NotFound] resource not found",
		},
		{
			name:    "error with underlying error",
			code:    codes.Internal,
			message: "internal error",
			err:     errors.New("database connection failed"),
			want:    "[Internal] internal error: database connection failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sdkErr := NewSDKError(tt.code, tt.message, tt.err)
			assert.Equal(t, tt.code, sdkErr.Code)
			assert.Equal(t, tt.message, sdkErr.Message)
			assert.Equal(t, tt.err, sdkErr.Err)
			assert.Equal(t, tt.want, sdkErr.Error())
		})
	}
}

func TestFromGRPCError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantCode codes.Code
		wantNil  bool
	}{
		{
			name:    "nil error",
			err:     nil,
			wantNil: true,
		},
		{
			name:     "not found error",
			err:      status.Error(codes.NotFound, "user not found"),
			wantCode: codes.NotFound,
		},
		{
			name:     "invalid argument error",
			err:      status.Error(codes.InvalidArgument, "invalid email"),
			wantCode: codes.InvalidArgument,
		},
		{
			name:     "non-grpc error",
			err:      errors.New("generic error"),
			wantCode: codes.Unknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sdkErr := FromGRPCError(tt.err)

			if tt.wantNil {
				assert.Nil(t, sdkErr)
			} else {
				assert.NotNil(t, sdkErr)
				assert.Equal(t, tt.wantCode, sdkErr.Code)
			}
		})
	}
}

func TestIsNotFound(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "sdk not found error",
			err:  NewSDKError(codes.NotFound, "not found", nil),
			want: true,
		},
		{
			name: "grpc not found error",
			err:  status.Error(codes.NotFound, "not found"),
			want: true,
		},
		{
			name: "other error",
			err:  NewSDKError(codes.Internal, "internal", nil),
			want: false,
		},
		{
			name: "nil error",
			err:  nil,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, IsNotFound(tt.err))
		})
	}
}

func TestIsAlreadyExists(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "sdk already exists error",
			err:  NewSDKError(codes.AlreadyExists, "already exists", nil),
			want: true,
		},
		{
			name: "grpc already exists error",
			err:  status.Error(codes.AlreadyExists, "already exists"),
			want: true,
		},
		{
			name: "other error",
			err:  NewSDKError(codes.Internal, "internal", nil),
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, IsAlreadyExists(tt.err))
		})
	}
}

func TestIsInvalidArgument(t *testing.T) {
	assert.True(t, IsInvalidArgument(NewSDKError(codes.InvalidArgument, "invalid", nil)))
	assert.True(t, IsInvalidArgument(status.Error(codes.InvalidArgument, "invalid")))
	assert.False(t, IsInvalidArgument(NewSDKError(codes.NotFound, "not found", nil)))
}

func TestIsUnauthenticated(t *testing.T) {
	assert.True(t, IsUnauthenticated(NewSDKError(codes.Unauthenticated, "unauthenticated", nil)))
	assert.True(t, IsUnauthenticated(status.Error(codes.Unauthenticated, "unauthenticated")))
	assert.False(t, IsUnauthenticated(NewSDKError(codes.NotFound, "not found", nil)))
}

func TestIsPermissionDenied(t *testing.T) {
	assert.True(t, IsPermissionDenied(NewSDKError(codes.PermissionDenied, "permission denied", nil)))
	assert.True(t, IsPermissionDenied(status.Error(codes.PermissionDenied, "permission denied")))
	assert.False(t, IsPermissionDenied(NewSDKError(codes.NotFound, "not found", nil)))
}

func TestIsUnavailable(t *testing.T) {
	assert.True(t, IsUnavailable(NewSDKError(codes.Unavailable, "unavailable", nil)))
	assert.True(t, IsUnavailable(status.Error(codes.Unavailable, "unavailable")))
	assert.False(t, IsUnavailable(NewSDKError(codes.NotFound, "not found", nil)))
}

func TestIsDeadlineExceeded(t *testing.T) {
	assert.True(t, IsDeadlineExceeded(NewSDKError(codes.DeadlineExceeded, "deadline exceeded", nil)))
	assert.True(t, IsDeadlineExceeded(status.Error(codes.DeadlineExceeded, "deadline exceeded")))
	assert.False(t, IsDeadlineExceeded(NewSDKError(codes.NotFound, "not found", nil)))
}

func TestSDKErrorUnwrap(t *testing.T) {
	underlyingErr := errors.New("underlying error")
	sdkErr := NewSDKError(codes.Internal, "internal error", underlyingErr)

	assert.Equal(t, underlyingErr, errors.Unwrap(sdkErr))
}

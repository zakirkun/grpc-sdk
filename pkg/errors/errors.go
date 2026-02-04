package errors

import (
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SDKError represents a custom error type for the SDK
type SDKError struct {
	Code    codes.Code
	Message string
	Err     error
}

// Error implements the error interface
func (e *SDKError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// Unwrap returns the underlying error
func (e *SDKError) Unwrap() error {
	return e.Err
}

// NewSDKError creates a new SDK error
func NewSDKError(code codes.Code, message string, err error) *SDKError {
	return &SDKError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// FromGRPCError converts a gRPC error to an SDK error
func FromGRPCError(err error) *SDKError {
	if err == nil {
		return nil
	}

	st, ok := status.FromError(err)
	if !ok {
		return &SDKError{
			Code:    codes.Unknown,
			Message: "unknown error",
			Err:     err,
		}
	}

	return &SDKError{
		Code:    st.Code(),
		Message: st.Message(),
		Err:     err,
	}
}

// IsNotFound checks if the error is a NotFound error
func IsNotFound(err error) bool {
	if sdkErr, ok := err.(*SDKError); ok {
		return sdkErr.Code == codes.NotFound
	}
	return status.Code(err) == codes.NotFound
}

// IsAlreadyExists checks if the error is an AlreadyExists error
func IsAlreadyExists(err error) bool {
	if sdkErr, ok := err.(*SDKError); ok {
		return sdkErr.Code == codes.AlreadyExists
	}
	return status.Code(err) == codes.AlreadyExists
}

// IsInvalidArgument checks if the error is an InvalidArgument error
func IsInvalidArgument(err error) bool {
	if sdkErr, ok := err.(*SDKError); ok {
		return sdkErr.Code == codes.InvalidArgument
	}
	return status.Code(err) == codes.InvalidArgument
}

// IsUnauthenticated checks if the error is an Unauthenticated error
func IsUnauthenticated(err error) bool {
	if sdkErr, ok := err.(*SDKError); ok {
		return sdkErr.Code == codes.Unauthenticated
	}
	return status.Code(err) == codes.Unauthenticated
}

// IsPermissionDenied checks if the error is a PermissionDenied error
func IsPermissionDenied(err error) bool {
	if sdkErr, ok := err.(*SDKError); ok {
		return sdkErr.Code == codes.PermissionDenied
	}
	return status.Code(err) == codes.PermissionDenied
}

// IsUnavailable checks if the error is an Unavailable error
func IsUnavailable(err error) bool {
	if sdkErr, ok := err.(*SDKError); ok {
		return sdkErr.Code == codes.Unavailable
	}
	return status.Code(err) == codes.Unavailable
}

// IsDeadlineExceeded checks if the error is a DeadlineExceeded error
func IsDeadlineExceeded(err error) bool {
	if sdkErr, ok := err.(*SDKError); ok {
		return sdkErr.Code == codes.DeadlineExceeded
	}
	return status.Code(err) == codes.DeadlineExceeded
}

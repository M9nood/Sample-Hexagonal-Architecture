package domains

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
)

// ErrorCode represents a unique error code
type ErrorCode string

const (
	// User errors
	ErrCodeUserNotFound      ErrorCode = "USER_NOT_FOUND"
	ErrCodeUserAlreadyExists ErrorCode = "USER_ALREADY_EXISTS"
	ErrCodeInvalidUserData   ErrorCode = "INVALID_USER_DATA"
	ErrCodeUserInactive      ErrorCode = "USER_INACTIVE"

	// Authentication errors
	ErrCodeInvalidCredentials ErrorCode = "INVALID_CREDENTIALS"
	ErrCodeUnauthorized       ErrorCode = "UNAUTHORIZED"
	ErrCodeTokenExpired       ErrorCode = "TOKEN_EXPIRED"
	ErrCodeInvalidToken       ErrorCode = "INVALID_TOKEN"

	// Authorization errors
	ErrCodeForbidden         ErrorCode = "FORBIDDEN"
	ErrCodeInsufficientScope ErrorCode = "INSUFFICIENT_SCOPE"

	// Binding errors
	ErrCodeBindingNotFound      ErrorCode = "BINDING_NOT_FOUND"
	ErrCodeBindingAlreadyExists ErrorCode = "BINDING_ALREADY_EXISTS"

	// Identity errors
	ErrCodeIdentityNotFound      ErrorCode = "IDENTITY_NOT_FOUND"
	ErrCodeIdentityAlreadyExists ErrorCode = "IDENTITY_ALREADY_EXISTS"
	ErrCodeProviderNotFound      ErrorCode = "PROVIDER_NOT_FOUND"

	// General errors
	ErrCodeInternal         ErrorCode = "INTERNAL_ERROR"
	ErrCodeInvalidRequest   ErrorCode = "INVALID_REQUEST"
	ErrCodeValidationFailed ErrorCode = "VALIDATION_FAILED"
	ErrCodeNotFound         ErrorCode = "NOT_FOUND"
	ErrCodeConflict         ErrorCode = "CONFLICT"
	ErrCodeBadRequest       ErrorCode = "BAD_REQUEST"
)

// ValidationError represents a validation error for a specific field
type ValidationError struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

// AppError represents a structured application error
type AppError struct {
	Code       ErrorCode         `json:"code"`
	Title      string            `json:"title"`
	Detail     string            `json:"details,omitempty"`
	StatusCode int               `json:"-"`
	Err        error             `json:"-"`
	Errors     []ValidationError `json:"errors,omitempty"`
	Metadata   map[string]any    `json:"meta,omitempty"`
}

func (e *AppError) LogValue() slog.Value {
	attrs := []slog.Attr{
		slog.String("code", string(e.Code)),
		slog.String("title", e.Title),
	}

	if e.Detail != "" {
		attrs = append(attrs, slog.String("detail", e.Detail))
	}

	if e.Err != nil {
		attrs = append(attrs, slog.Any("err", e.Err))
	}

	if len(e.Metadata) > 0 {
		attrs = append(attrs, slog.Any("meta", e.Metadata))
	}

	if len(e.Errors) > 0 {
		attrs = append(attrs, slog.Any("validation_errors", e.Errors))
	}

	return slog.GroupValue(attrs...)
}

// NewAppError creates a new application error
func NewAppError(code ErrorCode, title string, statusCode int) *AppError {
	return &AppError{
		Code:       code,
		Title:      title,
		StatusCode: statusCode,
	}
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s (%v)", e.Code, e.Title, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Title)
}

// Unwrap implements the unwrap interface for errors.Is and errors.As
func (e *AppError) Unwrap() error {
	return e.Err
}

// WithMeta adds metadata to the error
func (e *AppError) WithMeta(key string, value any) *AppError {
	if e.Metadata == nil {
		e.Metadata = make(map[string]any)
	}
	e.Metadata[key] = value
	return e
}

// WithDetails adds details to the error
func (e *AppError) WithDetails(details string) *AppError {
	e.Detail = details
	return e
}

// WithValidationError adds a validation error for a specific field
func (e *AppError) WithValidationError(name, reason string) *AppError {
	e.Errors = append(e.Errors, ValidationError{
		Name:   name,
		Reason: reason,
	})
	return e
}

// WithError wraps an underlying error
func (e *AppError) WithError(err error) *AppError {
	e.Err = err
	return e
}

// Common error constructors

// ErrUserNotFound creates a user not found error
func ErrUserNotFound(identifier string) *AppError {
	return NewAppError(
		ErrCodeUserNotFound,
		"User not found",
		http.StatusNotFound,
	).WithMeta("identifier", identifier)
}

// ErrUserAlreadyExists creates a user already exists error
func ErrUserAlreadyExists(identifier string) *AppError {
	return NewAppError(
		ErrCodeUserAlreadyExists,
		"User already exists",
		http.StatusConflict,
	).WithMeta("identifier", identifier)
}

// ErrInvalidCredentials creates an invalid credentials error
func ErrInvalidCredentials() *AppError {
	return NewAppError(
		ErrCodeInvalidCredentials,
		"Invalid email or password",
		http.StatusUnauthorized,
	)
}

// ErrUnauthorized creates an unauthorized error
func ErrUnauthorized(message string) *AppError {
	return NewAppError(
		ErrCodeUnauthorized,
		message,
		http.StatusUnauthorized,
	)
}

// ErrForbidden creates a forbidden error
func ErrForbidden(message string) *AppError {
	return NewAppError(
		ErrCodeForbidden,
		message,
		http.StatusForbidden,
	)
}

// ErrBindingNotFound creates a binding not found error
func ErrBindingNotFound(userID int, partner string) *AppError {
	return NewAppError(
		ErrCodeBindingNotFound,
		"User binding not found",
		http.StatusNotFound,
	).WithMeta("user_id", userID).WithMeta("partner", partner)
}

// ErrBindingAlreadyExists creates a binding already exists error
func ErrBindingAlreadyExists(userID int, partner string) *AppError {
	return NewAppError(
		ErrCodeBindingAlreadyExists,
		"User binding already exists",
		http.StatusConflict,
	).WithMeta("user_id", userID).WithMeta("partner", partner)
}

// ErrIdentityNotFound creates an identity not found error
func ErrIdentityNotFound(userID int) *AppError {
	return NewAppError(
		ErrCodeIdentityNotFound,
		"Identity not found",
		http.StatusNotFound,
	).WithMeta("user_id", userID)
}

// ErrProviderNotFound creates a provider not found error
func ErrProviderNotFound(provider string) *AppError {
	return NewAppError(
		ErrCodeProviderNotFound,
		"Provider not found",
		http.StatusNotFound,
	).WithMeta("provider", provider)
}

// ErrInvalidRequest creates an invalid request error
func ErrInvalidRequest(message string) *AppError {
	return NewAppError(
		ErrCodeInvalidRequest,
		message,
		http.StatusBadRequest,
	)
}

// ErrValidationFailed creates a validation failed error
func ErrValidationFailed(details string) *AppError {
	return NewAppError(
		ErrCodeValidationFailed,
		"Validation failed",
		http.StatusBadRequest,
	).WithDetails(details)
}

// ErrInternal creates an internal server error
func ErrInternal(err error) *AppError {
	return NewAppError(
		ErrCodeInternal,
		"Internal server error",
		http.StatusInternalServerError,
	).WithError(err)
}

// Helper functions for error checking

// IsAppError checks if an error is an AppError
func IsAppError(err error) bool {
	var appErr *AppError
	return errors.As(err, &appErr)
}

// AsAppError converts an error to an AppError if possible
func AsAppError(err error) (*AppError, bool) {
	var appErr *AppError
	ok := errors.As(err, &appErr)
	return appErr, ok
}

// GetStatusCode returns the HTTP status code for an error
func GetStatusCode(err error) int {
	if appErr, ok := AsAppError(err); ok {
		return appErr.StatusCode
	}
	return http.StatusInternalServerError
}

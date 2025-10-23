package errors

import (
	"fmt"
	"net/http"
)

// Error represents a MarzPay-specific error
type Error struct {
	Message string `json:"message"`
	Code    string `json:"code"`
	Status  int    `json:"status"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// Error implements the error interface
func (e *Error) Error() string {
	return e.Message
}

// New creates a new MarzPay error
func New(message, code string, status int) *Error {
	return &Error{
		Message: message,
		Code:    code,
		Status:  status,
		Details: make(map[string]interface{}),
	}
}

// WithDetails adds details to the error
func (e *Error) WithDetails(details map[string]interface{}) *Error {
	e.Details = details
	return e
}

// FromResponse creates an error from API response
func FromResponse(message, code string, status int) *Error {
	return New(message, code, status)
}

// NetworkError creates a network error
func NetworkError(message string) *Error {
	if message == "" {
		message = "Network request failed"
	}
	return New(message, "NETWORK_ERROR", 0)
}

// ValidationError creates a validation error
func ValidationError(message string, details map[string]interface{}) *Error {
	return New(message, "VALIDATION_ERROR", 400).WithDetails(details)
}

// AuthenticationError creates an authentication error
func AuthenticationError(message string) *Error {
	if message == "" {
		message = "Authentication failed"
	}
	return New(message, "AUTHENTICATION_ERROR", http.StatusUnauthorized)
}

// AuthorizationError creates an authorization error
func AuthorizationError(message string) *Error {
	if message == "" {
		message = "Authorization failed"
	}
	return New(message, "AUTHORIZATION_ERROR", http.StatusForbidden)
}

// NotFoundError creates a not found error
func NotFoundError(message string) *Error {
	if message == "" {
		message = "Resource not found"
	}
	return New(message, "NOT_FOUND_ERROR", http.StatusNotFound)
}

// RateLimitError creates a rate limit error
func RateLimitError(message string) *Error {
	if message == "" {
		message = "Rate limit exceeded"
	}
	return New(message, "RATE_LIMIT_ERROR", http.StatusTooManyRequests)
}

// ServerError creates a server error
func ServerError(message string) *Error {
	if message == "" {
		message = "Internal server error"
	}
	return New(message, "SERVER_ERROR", http.StatusInternalServerError)
}

// IsMarzPayError checks if an error is a MarzPay error
func IsMarzPayError(err error) bool {
	_, ok := err.(*Error)
	return ok
}

// GetMarzPayError extracts MarzPay error from error interface
func GetMarzPayError(err error) (*Error, bool) {
	marzPayErr, ok := err.(*Error)
	return marzPayErr, ok
}



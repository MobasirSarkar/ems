package emserr

import (
	"fmt"
	"runtime"
)

// ErrorType defines the classification of errors.
type ErrorType string

const (
	VALIDATION   ErrorType = "VALIDATION"
	CONFLICT     ErrorType = "CONFLICT"
	INTERNAL     ErrorType = "INTERNAL"
	UNAUTHORIZED ErrorType = "UNAUTHORIZED"
	NOT_FOUND    ErrorType = "NOT_FOUND"
)

// Error represents the custom error engine struct.
type Error struct {
	Type        ErrorType
	Message     string
	InternalErr error
	Operation   string
	StackTrace  string
}

// Error implements the error interface.
func (e Error) Error() string {
	return fmt.Sprintf("[%s] OP: %s - MSG: %s | INT: %v", e.Type, e.Operation, e.Message, e.InternalErr)
}

// Unwrap allows for error chain inspection.
func (e Error) Unwrap() error {
	return e.InternalErr
}

// New creates a new wrapped error.
func New(errType ErrorType, msg string, internal error, op string) Error {
	stack := make([]byte, 1024)
	n := runtime.Stack(stack, false)
	return Error{
		Type:        errType,
		Message:     msg,
		InternalErr: internal,
		Operation:   op,
		StackTrace:  string(stack[:n]),
	}
}

// NewInternal creates an internal server error.
func NewInternal(internal error, op string) Error {
	return New(INTERNAL, "internal server error", internal, op)
}

// NewValidation creates a validation error.
func NewValidation(msg string, internal error, op string) Error {
	return New(VALIDATION, msg, internal, op)
}

package errors

import (
	"errors"
	"fmt"
	"net/http"
)

// DomainError represents a business/domain error with HTTP status code.
type DomainError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"-"`
}

func (e *DomainError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// HTTPStatus returns the HTTP status code associated with the error.
func (e *DomainError) HTTPStatus() int {
	return e.Status
}

// Predefined constructors.

func NotFound(code, msg string) *DomainError {
	return &DomainError{Code: code, Message: msg, Status: http.StatusNotFound}
}

func BadRequest(code, msg string) *DomainError {
	return &DomainError{Code: code, Message: msg, Status: http.StatusBadRequest}
}

func Conflict(code, msg string) *DomainError {
	return &DomainError{Code: code, Message: msg, Status: http.StatusConflict}
}

func Unauthorized(code, msg string) *DomainError {
	return &DomainError{Code: code, Message: msg, Status: http.StatusUnauthorized}
}

func Internal(code, msg string) *DomainError {
	return &DomainError{Code: code, Message: msg, Status: http.StatusInternalServerError}
}

// IsDomainError checks whether err is a *DomainError.
func IsDomainError(err error) (*DomainError, bool) {
	var de *DomainError
	if errors.As(err, &de) {
		return de, true
	}
	return nil, false
}

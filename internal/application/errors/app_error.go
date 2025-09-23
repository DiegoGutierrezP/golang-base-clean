package errors

import (
	"fmt"
	"net/http"
)

// AppError define un error de aplicación con más contexto
type AppError struct {
	StatusCode  int    // Código HTTP (400, 404, 500, etc.)
	Message     string // Mensaje para el cliente
	OriginError error
}

func (e *AppError) Error() string {
	if e.OriginError != nil {
		return fmt.Sprintf("status=%d, message=%s, origin=%s", e.StatusCode, e.Message, e.OriginError.Error())
	}
	return fmt.Sprintf("status=%d, message=%s", e.StatusCode, e.Message)
}

// Helpers

func NewBadRequestException(msg string, err error) *AppError {
	return &AppError{StatusCode: http.StatusBadRequest, Message: msg, OriginError: err}
}

func NewUnauthorizedException(msg string, err error) *AppError {
	return &AppError{StatusCode: http.StatusUnauthorized, Message: msg, OriginError: err}
}

func NewNotFoundException(msg string, err error) *AppError {
	return &AppError{StatusCode: http.StatusNotFound, Message: msg, OriginError: err}
}

func NewInternalException(msg string, err error) *AppError {
	return &AppError{StatusCode: http.StatusInternalServerError, Message: msg, OriginError: err}
}

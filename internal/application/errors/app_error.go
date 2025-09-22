package errors

import (
	"fmt"
	"net/http"
)

// AppError define un error de aplicación con más contexto
type AppError struct {
	StatusCode int    // Código HTTP (400, 404, 500, etc.)
	Message    string // Mensaje para el cliente
	Detail     string // Detalle técnico (para logs internos)
}

func (e *AppError) Error() string {
	return fmt.Sprintf("status=%d, message=%s, detail=%s", e.StatusCode, e.Message, e.Detail)
}

// Helpers
func NewBadRequestException(msg string, detail string) *AppError {
	return &AppError{StatusCode: http.StatusBadRequest, Message: msg, Detail: detail}
}

func NewUnauthorizedException(msg string, detail string) *AppError {
	return &AppError{StatusCode: http.StatusUnauthorized, Message: msg, Detail: detail}
}

func NewNotFoundException(msg string, detail string) *AppError {
	return &AppError{StatusCode: http.StatusNotFound, Message: msg, Detail: detail}
}

func NewInternalException(msg string, detail string) *AppError {
	return &AppError{StatusCode: http.StatusInternalServerError, Message: msg, Detail: detail}
}

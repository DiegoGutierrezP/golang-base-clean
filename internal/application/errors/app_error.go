package errors

import (
	"fmt"
	"msa-auth-mfa/internal/domain/constants/appcode"
	"net/http"
)

// AppError define un error de aplicación con más contexto
type AppError struct {
	StatusCode  int // Código HTTP (400, 404, 500, etc.)
	AppCode     appcode.AppCode
	Message     string // Mensaje para el cliente
	OriginError error
	Data        any
}

func (e *AppError) Error() string {
	// if e.OriginError != nil {
	// 	return fmt.Sprintf("status=%d, appCode=%s, message=%s, origin=%s",
	// 		e.StatusCode, e.AppCode, e.Message, e.OriginError.Error())
	// }
	// return fmt.Sprintf("status=%d, appCode=%s, message=%s",
	// 	e.StatusCode, e.AppCode, e.Message)
	if e.OriginError != nil {
		return fmt.Sprintf("%s, %s", e.Message, e.OriginError.Error())
	}
	return e.Message
}

// Helpers

func NewBadRequestException(msg string, appCode appcode.AppCode, err error) *AppError {
	return &AppError{StatusCode: http.StatusBadRequest, Message: msg, OriginError: err, AppCode: appCode}
}

func NewUnauthorizedException(msg string, appCode appcode.AppCode, err error) *AppError {
	return &AppError{StatusCode: http.StatusUnauthorized, Message: msg, OriginError: err, AppCode: appCode}
}

func NewNotFoundException(msg string, appCode appcode.AppCode, err error) *AppError {
	return &AppError{StatusCode: http.StatusNotFound, Message: msg, OriginError: err, AppCode: appCode}
}

func NewInternalException(msg string, appCode appcode.AppCode, err error) *AppError {
	return &AppError{StatusCode: http.StatusInternalServerError, Message: msg, OriginError: err, AppCode: appCode}
}

func NewRequestValidationException(err error) *AppError {
	return &AppError{StatusCode: http.StatusUnprocessableEntity, Message: "Datos no válidos o incompletos", OriginError: err, AppCode: appcode.InvalidRequestFormat}
}

func NewCustomException(exception AppError) *AppError {
	return &exception
}

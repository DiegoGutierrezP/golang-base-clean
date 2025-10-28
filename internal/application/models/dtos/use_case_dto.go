package dtos

import "msa-auth-mfa/internal/domain/constants/appcode"

type UseCaseBaseDto[T any] struct {
	Code    appcode.AppCode
	Message string
	Data    T
}

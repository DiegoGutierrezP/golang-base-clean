package responses

import "msa-auth-mfa/internal/domain/constants/appcode"

type UseCaseBaseResponse[T any] struct {
	Code    appcode.AppCode
	Message string
	Data    T
}

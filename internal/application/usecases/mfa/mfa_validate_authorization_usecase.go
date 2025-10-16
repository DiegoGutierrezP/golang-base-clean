package mfa

import (
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/infrastructure/services"
)

type MfaValidateAuthorizationUseCase struct {
	tokenSignerService *services.TokenSignerService
}

func NewMfaValidateAuthorizationUseCase(tokenSignerService *services.TokenSignerService) *MfaValidateAuthorizationUseCase {
	return &MfaValidateAuthorizationUseCase{
		tokenSignerService: tokenSignerService,
	}
}

func (uc *MfaValidateAuthorizationUseCase) Execute(token string) (*responses.UseCaseBaseResponse[any], error) {

	payload, err := uc.tokenSignerService.ValidateMfaToken(token)
	if err != nil {
		return nil, err
	}

	return &responses.UseCaseBaseResponse[any]{
		Message: "MFA authorization validated",
		Data:    payload,
	}, nil
}

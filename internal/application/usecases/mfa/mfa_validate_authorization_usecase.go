package mfa

import (
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/infrastructure/services"
)

type MfaValidateAuthorizationUseCase struct {
	mfaService *services.MfaService
}

func NewMfaValidateAuthorizationUseCase(mfaService *services.MfaService) *MfaValidateAuthorizationUseCase {
	return &MfaValidateAuthorizationUseCase{
		mfaService: mfaService,
	}
}

func (uc *MfaValidateAuthorizationUseCase) Execute(token string) (*responses.UseCaseBaseResponse[any], error) {

	payload, err := uc.mfaService.ValidateMfaToken(token)
	if err != nil {
		return nil, err
	}

	return &responses.UseCaseBaseResponse[any]{
		Message: "MFA authorization validated",
		Data:    payload,
	}, nil
}

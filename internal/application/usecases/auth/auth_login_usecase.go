package auth

import (
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/infrastructure/services"
)

type AuthLoginUseCase struct {
	calimacoService *services.CalimacoService
}

func NewAuthLoginUseCase(calimacoService *services.CalimacoService) *AuthLoginUseCase {
	return &AuthLoginUseCase{calimacoService: calimacoService}
}

func (uc *AuthLoginUseCase) Execute(rq *requests.AuthLoginRequest) (any, error) {

	company := "ATP"
	resp, err := uc.calimacoService.Login(rq.Alias, rq.Password, rq.Captcha, company)

	if err != nil {
		// c.Log.WithError(err).Error("failed to create address")
		return nil, appErrors.NewBadRequestException("Error al llamar la api calimaco ", err.Error())
	}

	//TODO: verify if client exists in mfs db

	return resp.User, nil
}

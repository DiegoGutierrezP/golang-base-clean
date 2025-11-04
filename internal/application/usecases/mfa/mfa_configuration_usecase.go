package mfa

import (
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/infrastructure/gateways"
	"msa-auth-mfa/internal/infrastructure/repositories"
)

type MfaAConfigurationUseCase struct {
	calimacoGateway *gateways.CalimacoGateway
	userRepository  *repositories.UserRepository
}

func NewMfaAConfigurationUseCase(
	calimacoGateway *gateways.CalimacoGateway,
	userRepository *repositories.UserRepository,
) *MfaAConfigurationUseCase {

	return &MfaAConfigurationUseCase{
		calimacoGateway: calimacoGateway,
		userRepository:  userRepository,
	}
}

func (uc *MfaAConfigurationUseCase) Execute(rq *requests.MfaConfigurationRequest, userId int64) error {

	user, err := uc.userRepository.FindById(userId)

	if err != nil {
		return appErrors.NewInternalException("Ocurrio al obtener el usuario", "", err)
	}

	if user == nil {
		return appErrors.NewBadRequestException("Usuario no encontrado", "", nil)
	}

	if rq.Activate != nil {
		user.MfaActive = *rq.Activate
	}
	if rq.SuggestActivation != nil {
		user.MfaSuggestion = *rq.SuggestActivation
	}
	if rq.DeliveryMethod != nil {
		user.MfaMethod = *rq.DeliveryMethod
	}

	if err := uc.userRepository.Update(user); err != nil {
		return appErrors.NewInternalException("Ocurrio un error al actualizar la configuración MFA", "", err)
	}

	return nil
}

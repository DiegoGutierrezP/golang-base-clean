package mfa

import (
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/infrastructure/gateways"
	"msa-auth-mfa/internal/infrastructure/repositories"

	"go.uber.org/zap"
)

type MfaAConfigurationUseCase struct {
	calimacoGateway *gateways.CalimacoGateway
	userRepository  *repositories.UserRepository
	logger          *zap.Logger
}

func NewMfaAConfigurationUseCase(
	calimacoGateway *gateways.CalimacoGateway,
	userRepository *repositories.UserRepository,
	logger *zap.Logger,
) *MfaAConfigurationUseCase {

	return &MfaAConfigurationUseCase{
		calimacoGateway: calimacoGateway,
		userRepository:  userRepository,
		logger:          logger,
	}
}

func (uc *MfaAConfigurationUseCase) Execute(rq *requests.MfaConfigurationRequest, userId int64) error {
	uc.logger.Info(
		"MFA configuration execute started",
		zap.Bool("Activate", *rq.Activate),
		zap.Bool("SuggestActivation", *rq.SuggestActivation),
		zap.String("DeliveryMethod", string(*rq.DeliveryMethod)),
	)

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

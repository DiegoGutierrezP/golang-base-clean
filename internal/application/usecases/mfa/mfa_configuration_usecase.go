package mfa

import (
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/application/models/responses"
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

func (uc *MfaAConfigurationUseCase) Execute(rq *requests.MfaConfigurationRequest, userId int64) (*responses.MfaConfigurationResponse, error) {
	uc.logger.Info(
		"MFA configuration execute started",
		zap.Any("request", rq),
	)

	user, err := uc.userRepository.FindById(userId)

	if err != nil {
		return nil, appErrors.NewInternalException("Ocurrio al obtener el usuario", "", err)
	}

	if user == nil {
		return nil, appErrors.NewBadRequestException("Usuario no encontrado", "", nil)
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
		return nil, appErrors.NewInternalException("Ocurrio un error al actualizar la configuración MFA", "", err)
	}

	return &responses.MfaConfigurationResponse{
		MfaActive:     &user.MfaActive,
		MfaSuggestion: &user.MfaSuggestion,
		MfaMethod:     string(user.MfaMethod),
	}, nil
}

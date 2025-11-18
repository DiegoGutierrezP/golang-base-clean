package mfa

import (
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/infrastructure/repositories"

	"go.uber.org/zap"
)

type MfaGetConfigurationUseCase struct {
	userRepository *repositories.UserRepository
	logger         *zap.Logger
}

func NewMfaGetConfigurationUseCase(
	userRepository *repositories.UserRepository,
	logger *zap.Logger,
) *MfaGetConfigurationUseCase {

	return &MfaGetConfigurationUseCase{
		userRepository: userRepository,
		logger:         logger,
	}
}

func (uc *MfaGetConfigurationUseCase) Execute(userId int64) (*responses.MfaConfigurationResponse, error) {
	user, err := uc.userRepository.FindById(userId)

	if err != nil {
		return nil, appErrors.NewInternalException("Ocurrio al obtener el usuario", "", err)
	}

	if user == nil {
		return nil, appErrors.NewBadRequestException("Usuario no encontrado", "", nil)
	}

	return &responses.MfaConfigurationResponse{
		MfaActive:     &user.MfaActive,
		MfaSuggestion: &user.MfaSuggestion,
		MfaMethod:     string(user.MfaMethod),
	}, nil
}

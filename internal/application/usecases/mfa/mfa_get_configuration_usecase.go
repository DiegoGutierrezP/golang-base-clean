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
		uc.logger.Error("Ocurrio al obtener el usuario", zap.Int64("UserId", userId), zap.Error(err))
		return nil, appErrors.NewInternalException("Ocurrio al obtener el usuario", "", err)
	}

	if user == nil {
		uc.logger.Error("Usuario no encontrado", zap.Int64("UserId", userId))
		return nil, appErrors.NewBadRequestException("Usuario no encontrado", "", nil)
	}

	return &responses.MfaConfigurationResponse{
		MfaActive:     &user.MfaActive,
		MfaSuggestion: &user.MfaSuggestion,
		MfaMethod:     string(user.MfaMethod),
	}, nil
}

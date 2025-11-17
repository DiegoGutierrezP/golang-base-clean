package mfa

import (
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/infrastructure/repositories"

	"go.uber.org/zap"
)

type MfaDeviceTrustUseCase struct {
	userDeviceRepository *repositories.UserDeviceRepository
	userRepository       *repositories.UserRepository
	logger               *zap.Logger
}

func NewMfaDeviceTrustUseCase(
	userDeviceRepository *repositories.UserDeviceRepository,
	userRepository *repositories.UserRepository,
	logger *zap.Logger,
) *MfaDeviceTrustUseCase {

	return &MfaDeviceTrustUseCase{
		userDeviceRepository: userDeviceRepository,
		userRepository:       userRepository,
		logger:               logger,
	}
}

func (uc *MfaDeviceTrustUseCase) Execute(rq *requests.MfaDeviceTrustRequest, userId int64) error {

	uc.logger.Info(
		"MFA device trust execute started",
		zap.String("DeviceId", rq.DeviceId),
		zap.Bool("Trusted", *rq.Trusted),
	)

	user, err := uc.userRepository.FindById(userId)

	if err != nil {
		return appErrors.NewInternalException("Ocurrio al obtener el usuario", "", err)
	}

	if user == nil {
		return appErrors.NewBadRequestException("Usuario no encontrado", "", nil)
	}

	device, err := uc.userDeviceRepository.FindByDeviceAndUserId(rq.DeviceId, userId)

	if err != nil {
		return appErrors.NewInternalException("Ocurrio al obtener el dispositivo del usuario", "", err)
	}

	if device == nil {
		return appErrors.NewBadRequestException("Dispositivo no encontrado para el usuario", "", nil)
	}

	isTrusted := false
	if rq.Trusted != nil {
		isTrusted = *rq.Trusted
	}
	device.IsTrusted = isTrusted

	if err := uc.userDeviceRepository.Update(device); err != nil {
		return appErrors.NewInternalException("Ocurrio un error al actualizar el estado de confianza del dispositivo", "", err)
	}

	return nil
}

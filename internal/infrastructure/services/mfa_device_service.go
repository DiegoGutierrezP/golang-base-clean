package services

import (
	"fmt"
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/config"
	"msa-auth-mfa/internal/domain/entities"
	"msa-auth-mfa/internal/infrastructure/repositories"
	"time"

	"github.com/google/uuid"
)

type MfaDeviceService struct {
	userDeviceRepository *repositories.UserDeviceRepository
}

func NewMfaDeviceService(
	userDeviceRepository *repositories.UserDeviceRepository,
	config *config.Config,
) *MfaDeviceService {

	return &MfaDeviceService{
		userDeviceRepository: userDeviceRepository,
	}
}

func (s *MfaDeviceService) ValidateDevice(deviceId string, userId int64) (bool, *entities.UserDevice, error) {
	device, err := s.userDeviceRepository.FindByDeviceAndUserId(deviceId, userId)

	if err != nil {
		return false, nil, appErrors.NewInternalException("Error al buscar al usuario en nuestra bd ", "", err)
	}

	fmt.Print("1")

	if device == nil {
		return false, nil, appErrors.NewBadRequestException("DeviceId invalido", "", err)
	}

	fmt.Print("2")

	if device.Status != 1 {
		return false, nil, appErrors.NewBadRequestException("DeviceId invalido: estado incorrecto", "", err)
	}

	fmt.Print("3")

	now := time.Now().UTC()

	if now.After(device.ExpiresAt) {

		s.userDeviceRepository.MarkAsExpired(deviceId)

		return false, nil, appErrors.NewBadRequestException("DeviceId invalido: estado incorrecto", "", err)
	}

	fmt.Print("4")

	return true, device, nil
}

func (s *MfaDeviceService) GenerateDevice(userId int64, data dtos.MfaGenerateDeviceDto) (*entities.UserDevice, error) {
	deviceId := uuid.New().String()

	now := time.Now().UTC()

	device := &entities.UserDevice{
		UserID:         userId,
		DeviceID:       deviceId,
		IpAddress:      data.IP,
		UserAgent:      data.UserAgent,
		RulesetVersion: data.RulesetVersion,
		IsTrusted:      true, //default
		Status:         1,
		ExpiresAt:      now.AddDate(0, 6, 0),
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := s.userDeviceRepository.Create(device); err != nil {
		return nil, appErrors.NewInternalException("Error al registrar el dispositivo", "", err)
	}

	return device, nil
}

func (s *MfaDeviceService) UpdateLastLogin(deviceId string) error {
	now := time.Now().UTC()

	if err := s.userDeviceRepository.UpdateLastLoginAt(deviceId, now); err != nil {
		return appErrors.NewInternalException("Error al actualizar el dispositivo", "", err)
	}

	return nil
}

package services

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/config"
	"msa-auth-mfa/internal/domain/entities"
	"msa-auth-mfa/internal/infrastructure/repositories"
	pkgdtos "msa-auth-mfa/pkg/dtos"
	"msa-auth-mfa/pkg/utils"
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

	if device == nil {
		return false, nil, appErrors.NewBadRequestException("DeviceId invalido", "", err)
	}

	if device.Status != 1 {
		return false, nil, appErrors.NewBadRequestException("DeviceId invalido: estado incorrecto", "", err)
	}

	now := time.Now().UTC()

	if now.After(device.ExpiresAt) {

		s.userDeviceRepository.MarkAsExpired(deviceId)

		return false, nil, appErrors.NewBadRequestException("DeviceId invalido: estado incorrecto", "", err)
	}

	return true, device, nil
}

func (s *MfaDeviceService) ValidateDeviceV2(deviceId string, userId int64, data *pkgdtos.ClientDeviceInfo) (bool, *entities.UserDevice, error) {
	device, err := s.userDeviceRepository.FindByDeviceAndUserId(deviceId, userId)

	if err != nil {
		return false, nil, appErrors.NewInternalException("Error al buscar al usuario en nuestra bd ", "", err)
	}

	if device == nil {
		return false, nil, appErrors.NewBadRequestException("DeviceId invalido", "", err)
	}

	if device.Status != 1 {
		return false, nil, appErrors.NewBadRequestException("DeviceId invalido: estado incorrecto", "", err)
	}

	now := time.Now().UTC()

	if now.After(device.ExpiresAt) {

		s.userDeviceRepository.MarkAsExpired(deviceId)

		return false, nil, appErrors.NewBadRequestException("DeviceId invalido: estado incorrecto", "", err)
	}

	incomingFingerprint, _ := s.generateFingerprint(data)

	if incomingFingerprint != device.DeviceFingerprint {
		return false, device, appErrors.NewBadRequestException("Infomación del dispositivo ha cambiado", "", err)
	}

	return true, device, nil
}

func (s *MfaDeviceService) GenerateDevice(userId int64, data *pkgdtos.ClientDeviceInfo, rulesetVersion string) (*entities.UserDevice, error) {
	deviceId := uuid.New().String()

	now := time.Now().UTC()

	deviceFingerprint, _ := s.generateFingerprint(data)

	deviceType := utils.GetDeviceType(data.UserAgent)
	platform := utils.GetPlatform(data.UserAgent)
	os := utils.GetOperatingSystem(data.UserAgent)

	device := &entities.UserDevice{
		UserID:            userId,
		DeviceID:          deviceId,
		DeviceFingerprint: deviceFingerprint,
		DeviceType:        deviceType,
		Platform:          platform + " / " + os,
		GeoLocation:       "",
		IpAddress:         data.IP,
		UserAgent:         data.UserAgent,
		RulesetVersion:    rulesetVersion,
		IsTrusted:         true, //default
		Status:            1,
		ExpiresAt:         now.AddDate(0, 6, 0),
		CreatedAt:         now,
		UpdatedAt:         now,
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

func (s *MfaDeviceService) generateFingerprint(info *pkgdtos.ClientDeviceInfo) (string, error) {
	// Serializar el struct a JSON
	data, err := json.Marshal(info)
	if err != nil {
		return "", err
	}

	// Calcular el hash SHA-256
	hash := sha256.Sum256(data)

	// Convertir el hash a una cadena hexadecimal
	return hex.EncodeToString(hash[:]), nil
}

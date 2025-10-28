package services

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/config"
	"msa-auth-mfa/internal/domain/constants"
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

func (s *MfaDeviceService) ValidateDevice(deviceId string, userId int64) (*entities.UserDevice, bool, error) {
	device, err := s.userDeviceRepository.FindByDeviceAndUserId(deviceId, userId)

	if err != nil {
		return nil, false, appErrors.NewInternalException("Error el dispositivo en nuestra bd ", "", err)
	}

	if device == nil {
		return nil, false, appErrors.NewBadRequestException("Device no existe", "", err)
	}

	if device.Status != 1 {
		return nil, false, appErrors.NewBadRequestException("Deviceid invalido: estado incorrecto", "", err)
	}

	now := time.Now().UTC()

	if now.After(device.ExpiresAt) {

		s.userDeviceRepository.MarkAsExpired(deviceId)

		return nil, false, appErrors.NewBadRequestException("DeviceId invalido: estado incorrecto", "", err)
	}

	return device, true, nil
}

func (s *MfaDeviceService) RegisterDevice(userId int64, data *pkgdtos.ClientDeviceInfo, rulesetVersion string) (*entities.UserDevice, error) {
	deviceId := uuid.New().String()

	now := time.Now().UTC()

	deviceFingerprint, _ := s.GenerateFingerprint(data)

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
		IsTrusted:         true, // default for the moment
		Status:            constants.UserDeviceStatusActive,
		ExpiresAt:         now.AddDate(0, 6, 0),
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := s.userDeviceRepository.Create(device); err != nil {
		return nil, appErrors.NewInternalException("Error al registrar el dispositivo", "", err)
	}

	return device, nil
}

func (s *MfaDeviceService) UpdateDeviceInfo(deviceId string, data *pkgdtos.ClientDeviceInfo) error {
	now := time.Now().UTC()

	deviceFingerprint, _ := s.GenerateFingerprint(data)

	deviceType := utils.GetDeviceType(data.UserAgent)
	platform := utils.GetPlatform(data.UserAgent)
	os := utils.GetOperatingSystem(data.UserAgent)

	device := &entities.UserDevice{
		DeviceFingerprint: deviceFingerprint,
		DeviceType:        deviceType,
		Platform:          platform + " / " + os,
		GeoLocation:       "",
		IpAddress:         data.IP,
		UserAgent:         data.UserAgent,
		UpdatedAt:         now,
	}

	if err := s.userDeviceRepository.UpdateByDeviceId(deviceId, device); err != nil {
		return appErrors.NewInternalException("Error al actualizar la información del dispositivo", "", err)
	}

	return nil
}

func (s *MfaDeviceService) UpdateLastLogin(deviceId string) error {
	now := time.Now().UTC()

	if err := s.userDeviceRepository.UpdateLastLoginAt(deviceId, now); err != nil {
		return appErrors.NewInternalException("Error al actualizar el dispositivo", "", err)
	}

	return nil
}

func (s *MfaDeviceService) IsSimilarDevice(data *pkgdtos.ClientDeviceInfo, storedFingerprint string) bool {
	incomingFingerprint, _ := s.GenerateFingerprint(data)
	return incomingFingerprint == storedFingerprint
}

func (s *MfaDeviceService) GenerateFingerprint(info *pkgdtos.ClientDeviceInfo) (string, error) {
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

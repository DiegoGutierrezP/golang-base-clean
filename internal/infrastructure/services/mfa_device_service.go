package services

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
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

func (s *MfaDeviceService) FindUserDevice(deviceId string, userId int64) (*entities.UserDevice, error) {
	device, err := s.userDeviceRepository.FindByDeviceAndUserId(deviceId, userId)

	if err != nil {
		// return nil, false, appErrors.NewInternalException("No se pudo consultar el dispositivo en la base de datos", appcode.MfaDeviceQueryFailed, err)
		return nil, fmt.Errorf("no se pudo consultar el dispositivo en la base de datos: %w", err)
	}

	if device == nil {
		// return nil, false, appErrors.NewBadRequestException("El dispositivo no está registrado para este usuario", appcode.MfaDeviceNotFound, err)
		return nil, nil
	}

	return device, nil
}

func (s *MfaDeviceService) ValidateDevice(deviceId string, userId int64) (*entities.UserDevice, bool, error) {
	device, err := s.userDeviceRepository.FindByDeviceAndUserId(deviceId, userId)

	if err != nil {
		// return nil, false, appErrors.NewInternalException("No se pudo consultar el dispositivo en la base de datos", appcode.MfaDeviceQueryFailed, err)
		return nil, false, fmt.Errorf("no se pudo consultar el dispositivo en la base de datos: %w", err)
	}

	if device == nil {
		// return nil, false, appErrors.NewBadRequestException("El dispositivo no está registrado para este usuario", appcode.MfaDeviceNotFound, err)
		return nil, false, fmt.Errorf("el dispositivo no está registrado para este usuario: %w", err)
	}

	if device.Status != 1 {
		// return nil, false, appErrors.NewBadRequestException("El dispositivo no está activo o tiene un estado inválido", appcode.MfaDeviceInvalidStatus, err)
		return nil, false, fmt.Errorf("el dispositivo no está activo o tiene un estado inválido: %w", err)
	}

	now := time.Now().UTC()

	if now.After(device.ExpiresAt) {

		s.userDeviceRepository.MarkAsExpired(deviceId)

		// return nil, false, appErrors.NewBadRequestException("El dispositivo ha expirado", appcode.MfaDeviceExpired, err)
		return nil, false, fmt.Errorf("el dispositivo ha expirado: %w", err)
	}

	return device, true, nil
}

func (s *MfaDeviceService) RegisterDevice(userId int64, data *pkgdtos.ClientDeviceInfo, rulesetVersion string) (*entities.UserDevice, error) {
	// id device is mobile we must not generate a identifier, only generate a new identifier is device type is desktop
	deviceId := data.ID
	if data.ID == "" {
		deviceId = uuid.New().String()
	}

	deviceFingerprint, _ := s.GenerateFingerprint(data)

	deviceType := utils.GetDeviceType(data.UserAgent)
	platform := utils.GetPlatform(data.UserAgent)
	os := utils.GetOperatingSystem(data.UserAgent)

	now := time.Now().UTC()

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
		IsTrusted:         false,
		Status:            constants.UserDeviceStatusActive,
		ExpiresAt:         now.AddDate(0, 6, 0),
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := s.userDeviceRepository.Create(device); err != nil {
		// return nil, appErrors.NewInternalException("No se pudo registrar el dispositivo en nuestra base de datos", appcode.MfaDeviceInsertFailed, err)
		return nil, fmt.Errorf("no se pudo registrar el dispositivo en nuestra base de datos: %w", err)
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
		// return appErrors.NewInternalException("No se pudo actualizar el dispositivo en nuestra base de datos", appcode.MfaDeviceUpdateFailed, err)
		return fmt.Errorf("no se pudo actualizar el dispositivo en nuestra base de datos: %w", err)
	}

	return nil
}

func (s *MfaDeviceService) UpdateLastLogin(deviceId string) error {
	now := time.Now().UTC()

	if err := s.userDeviceRepository.UpdateLastLoginAt(deviceId, now); err != nil {
		// return appErrors.NewInternalException("No se pudo actualizar la fecha de último acceso del dispositivo", appcode.MfaDeviceUpdateFailed, err)
		return fmt.Errorf("no se pudo actualizar la fecha de último acceso del dispositivo %w", err)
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

package repositories

import (
	"errors"
	"fmt"
	"msa-auth-mfa/internal/domain/constants"
	"msa-auth-mfa/internal/domain/entities"
	"time"

	"gorm.io/gorm"
)

type UserDeviceRepository struct {
	Repository[entities.UserDevice]
}

func NewUserDeviceRepository(db *gorm.DB) *UserDeviceRepository {
	return &UserDeviceRepository{
		Repository: Repository[entities.UserDevice]{DB: db},
	}
}

func (r *UserDeviceRepository) FindByDeviceAndUserId(deviceId string, userId int64) (*entities.UserDevice, error) {
	var userDevice entities.UserDevice

	err := r.DB.
		Where("device_id = ? AND user_id = ?", deviceId, userId).
		First(&userDevice).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// No se encontró el dispositivo para el usuario
			return nil, nil
		}
		// Otro error de la base de datos
		return nil, err
	}

	return &userDevice, nil
}

func (r *UserDeviceRepository) FindByDeviceId(deviceId string) (*entities.UserDevice, error) {
	var userDevice entities.UserDevice
	result := r.DB.Where("device_id = ?", deviceId).First(&userDevice)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			// usuario no existe
			return nil, nil
		}
		// error real de la BD
		return nil, result.Error
	}

	return &userDevice, nil
}

func (r *UserDeviceRepository) MarkAsExpired(deviceId string) error {
	if deviceId == "" {
		return fmt.Errorf("challengeId no puede estar vacío")
	}

	now := time.Now().UTC()

	updates := map[string]any{
		"status":     constants.UserDeviceStatusExpired,
		"updated_at": now,
	}

	result := r.DB.Model(&entities.UserDevice{}).
		Where("device_id = ?", deviceId).
		Updates(updates)

	if result.Error != nil {
		return fmt.Errorf("error actualizando el registro: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *UserDeviceRepository) UpdateByDeviceId(deviceId string, entity *entities.UserDevice) error {
	if deviceId == "" {
		return fmt.Errorf("challengeId no puede estar vacío")
	}

	now := time.Now().UTC()

	entity.UpdatedAt = now

	result := r.DB.Model(&entities.UserDevice{}).
		Where("device_id = ?", deviceId).
		Updates(entity)

	if result.Error != nil {
		return fmt.Errorf("error actualizando el registro: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *UserDeviceRepository) UpdateLastLoginAt(deviceId string, loginAt time.Time) error {
	if deviceId == "" {
		return fmt.Errorf("challengeId no puede estar vacío")
	}

	now := time.Now().UTC()

	updates := map[string]any{
		"last_login_at": loginAt,
		"updated_at":    now,
	}

	result := r.DB.Model(&entities.UserDevice{}).
		Where("device_id = ?", deviceId).
		Updates(updates)

	if result.Error != nil {
		return fmt.Errorf("error actualizando el registro: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

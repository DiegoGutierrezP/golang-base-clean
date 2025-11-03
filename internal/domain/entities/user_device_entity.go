package entities

import (
	"msa-auth-mfa/internal/domain/constants"
	"time"
)

type UserDevice struct {
	ID                int64                      `gorm:"primaryKey;autoIncrement"`
	UserID            int64                      `gorm:"column:user_id" `
	DeviceID          string                     `gorm:"uniqueIndex;not null;column:device_id" `
	DeviceFingerprint string                     `gorm:"column:device_fingerprint"`
	DeviceType        string                     `gorm:"column:device_type"`
	Platform          string                     `gorm:"column:platform"`
	IpAddress         string                     `gorm:"column:ip_address"`
	UserAgent         string                     `gorm:"column:user_agent"`
	GeoLocation       string                     `gorm:"column:geo_location"`
	RulesetVersion    string                     `gorm:"column:ruleset_version"`
	IsTrusted         bool                       `gorm:"default:false;column:is_trusted"`
	Status            constants.UserDeviceStatus `gorm:"column:status"` // 0: revoked, 1: active, 2: expired

	LastLoginAt time.Time `gorm:"column:last_login_at"`
	ExpiresAt   time.Time `gorm:"column:expires_at"`

	CreatedAt time.Time `gorm:"autoCreateTime;column:created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime;column:updated_at"`
}

func (UserDevice) TableName() string {
	return "sch_auth.user_devices"
}

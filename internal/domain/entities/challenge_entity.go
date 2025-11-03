package entities

import (
	"msa-auth-mfa/internal/domain/constants"
	"time"
)

type Challenge struct {
	ID                  int64                       `gorm:"primaryKey;autoIncrement;column:id"`
	UserID              int64                       `gorm:"not null;column:user_id"`
	ChallengeID         string                      `gorm:"type:varchar(100);not null;column:challenge_id"`
	Type                constants.ChallengeType     `gorm:"type:varchar(50);not null;column:type"` // AUTHENTICATION / AUTHORIZATION
	DeliveryMethod      constants.MfaDeliveryMethod `gorm:"type:varchar(50);column:delivery_method"`
	DeliveryDestination string                      `gorm:"type:varchar(200);column:delivery_destination"`
	OtpHash             string                      `gorm:"type:varchar(256);column:otp_hash"`
	ClientIP            *string                     `gorm:"type:varchar(50);column:client_ip"`
	UserAgent           *string                     `gorm:"type:varchar(200);column:user_agent"`
	DeviceId            *string                     `gorm:"type:varchar(100);column:device_id"`
	Status              constants.ChallengeStatus   `gorm:"not null;column:status"` // pending, verified, expired (puedes mapear en constantes)
	ExpiresAt           time.Time                   `gorm:"not null;column:expires_at"`
	CreatedAt           time.Time                   `gorm:"autoCreateTime;column:created_at"`
	UpdatedAt           time.Time                   `gorm:"autoUpdateTime;column:updated_at"`
}

// TableName sobrescribe el nombre por defecto de la tabla
func (Challenge) TableName() string {
	return "sch_auth.challenges"
}

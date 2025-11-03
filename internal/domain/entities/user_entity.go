package entities

import (
	"msa-auth-mfa/internal/domain/constants"
	"time"
)

type User struct {
	ID         int64  `gorm:"primaryKey;autoIncrement"`
	CalimacoID int64  `gorm:"uniqueIndex;column:calimaco_id" `
	Alias      string `gorm:"size:200;uniqueIndex;not null;column:alias" `

	MfaActive     bool                        `gorm:"default:false;column:mfa_active"`
	MfaSecret     string                      `gorm:"size:255;column:mfa_secret" json:"-"` // solo backend
	MfaMethod     constants.MfaDeliveryMethod `gorm:"size:50;column:mfa_method"`
	MfaSuggestion bool                        `gorm:"default:false;column:mfa_suggestion"`

	Status int16 `gorm:"default:1;column:status"`

	CreatedAt time.Time `gorm:"autoCreateTime;column:created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime;column:updated_at"`
}

func (User) TableName() string {
	return "sch_auth.users"
}

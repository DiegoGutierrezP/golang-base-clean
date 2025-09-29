package entities

import (
	"msa-auth-mfa/internal/domain/constants/twofamethod"
	"time"
)

type User struct {
	ID         int64  `gorm:"primaryKey;autoIncrement"`
	CalimacoID int64  `gorm:"uniqueIndex;column:calimaco_id" `
	Alias      string `gorm:"size:200;uniqueIndex;not null;column:alias" `

	TwoFAActive bool                    `gorm:"default:false;column:twofa_active"`
	TwoFASecret string                  `gorm:"size:255;column:twofa_secret" json:"-"` // solo backend
	TwoFAMethod twofamethod.TwofaMethod `gorm:"size:50;column:twofa_method"`

	Status             int16      `gorm:"default:1;column:status"`
	LastLoginAt        *time.Time `gorm:"column:last_login_at"`
	SuggestEnableTwofa bool       `gorm:"default:false;column:suggest_enable_twofa"`

	CreatedAt time.Time `gorm:"autoCreateTime;column:created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime;column:updated_at"`
}

func (User) TableName() string {
	return "users"
}

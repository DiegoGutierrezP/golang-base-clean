package entities

import (
	"time"
)

type User struct {
	ID         int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	CalimacoID int64  `gorm:"uniqueIndex" json:"calimaco_id"`
	Alias      string `gorm:"size:200;uniqueIndex;not null" json:"alias"`

	TwoFAActive bool   `gorm:"column:twofa_active;default:false" json:"twofa_active"`
	TwoFASecret string `gorm:"column:twofa_secret;size:255" json:"-"` // solo backend
	TwoFAMethod string `gorm:"column:twofa_method;size:50" json:"twofa_method"`

	Status             int16      `gorm:"default:1" json:"status"`
	LastLoginAt        *time.Time `json:"last_login_at"`
	SuggestEnableTwofa bool       `gorm:"column:suggest_enable_twofa;default:false" json:"suggest_enable_twofa"`

	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (a *User) TableName() string {
	return "users"
}

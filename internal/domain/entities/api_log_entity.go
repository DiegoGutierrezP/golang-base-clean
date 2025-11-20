package entities

import (
	"time"
)

type ApiLog struct {
	ID        int64     `gorm:"primaryKey;autoIncrement;column:id"`
	Method    string    `gorm:"column:method"`
	Path      string    `gorm:"column:path"`
	Request   string    `gorm:"column:request"`
	Response  string    `gorm:"column:response"`
	Status    int       `gorm:"column:status"`
	IpAddress string    `gorm:"column:ip_address"`
	UserId    *int64    `gorm:"column:user_id"`
	CreatedAt time.Time `gorm:"autoCreateTime;column:created_at"`
}

func (ApiLog) TableName() string {
	return "sch_auth.api_logs"
}

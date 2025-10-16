package repositories

import (
	"msa-auth-mfa/internal/domain/entities"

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

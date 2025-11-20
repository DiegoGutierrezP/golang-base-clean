package repositories

import (
	"msa-auth-mfa/internal/domain/entities"

	"gorm.io/gorm"
)

type ApiLogRepository struct {
	Repository[entities.ApiLog]
}

func NewApiLogRepository(db *gorm.DB) *ApiLogRepository {
	return &ApiLogRepository{
		Repository: Repository[entities.ApiLog]{DB: db},
	}
}

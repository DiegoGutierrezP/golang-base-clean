package repositories

import (
	"msa-auth-mfa/internal/domain/entities"

	"gorm.io/gorm"
)

type ChallengeRepository struct {
	Repository[entities.Challenge]
}

func NewChallengeRepository(db *gorm.DB) *ChallengeRepository {
	return &ChallengeRepository{
		Repository: Repository[entities.Challenge]{DB: db},
	}
}

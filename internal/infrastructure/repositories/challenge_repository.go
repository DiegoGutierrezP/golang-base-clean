package repositories

import (
	"fmt"
	"msa-auth-mfa/internal/domain/constants"
	"msa-auth-mfa/internal/domain/entities"
	"time"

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

func (r *ChallengeRepository) MarkChallengeVerified(challengeId string) error {
	if challengeId == "" {
		return fmt.Errorf("challengeId no puede estar vacío")
	}

	updates := map[string]any{
		"status":     constants.ChallengeStatusVerified, // 1 = verificado
		"updated_at": time.Now().UTC(),                  // marca la hora actual
	}

	result := r.DB.Model(&entities.Challenge{}).
		Where("challenge_id = ?", challengeId).
		Updates(updates)

	if result.Error != nil {
		return fmt.Errorf("error actualizando challenge: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

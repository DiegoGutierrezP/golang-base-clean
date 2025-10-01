package repositories

import (
	"errors"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/domain/entities"
	"time"

	"gorm.io/gorm"
)

type UserRepository struct {
	Repository[entities.User]
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		Repository: Repository[entities.User]{DB: db},
	}
}

func (r *UserRepository) FindByCalimacoId(calimacoId int64) (*entities.User, error) {
	var user entities.User
	result := r.DB.Where("calimaco_id = ?", calimacoId).First(&user)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			// usuario no existe
			return nil, nil
		}
		// error real de la BD
		return nil, result.Error
	}

	return &user, nil
}

func (r *UserRepository) UpdateTwoFAMethod(calimacoId int64, payload *requests.MfaActivatedRequest) error {

	updates := map[string]interface{}{
		"updated_at": time.Now(),
	}

	if !payload.TwofaActivate {
		updates["twofa_active"] = false
	} else {
		updates["twofa_active"] = true
		updates["twofa_method"] = payload.TwofaMethod
	}

	result := r.DB.Model(&entities.User{}).Where("calimaco_id = ?", calimacoId).Updates(updates)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

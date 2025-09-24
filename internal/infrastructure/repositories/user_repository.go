package repositories

import (
	"errors"
	"msa-auth-mfa/internal/domain/entities"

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

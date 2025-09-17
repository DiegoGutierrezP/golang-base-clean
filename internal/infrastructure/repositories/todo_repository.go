package repositories

import (
	"msa-auth-mfa/internal/domain/entities"

	"gorm.io/gorm"
)

type TodoRepository struct {
	Repository[entities.Todo]
}

func NewTodoRepository(db *gorm.DB) *TodoRepository {
	return &TodoRepository{
		Repository: Repository[entities.Todo]{DB: db},
	}
}

func (r *TodoRepository) FindCompleted() ([]entities.Todo, error) {
	var todos []entities.Todo
	err := r.DB.Where("is_completed = ?", true).Find(&todos).Error
	return todos, err
}

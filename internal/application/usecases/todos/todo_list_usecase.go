package todos

import (
	"msa-auth-mfa/internal/domain/entities"
	"msa-auth-mfa/internal/infrastructure/repositories"
)

type TodoListUseCase struct {
	repo *repositories.TodoRepository
}

func NewTodoListUseCase(repo *repositories.TodoRepository) *TodoListUseCase {
	return &TodoListUseCase{repo: repo}
}

func (uc *TodoListUseCase) Execute() ([]entities.Todo, error) {
	return uc.repo.FindAll()
}

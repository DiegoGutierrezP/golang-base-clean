package todos

import (
	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/domain/entities"
	"msa-auth-mfa/internal/infrastructure/repositories"
)

type TodoInsertUseCase struct {
	todoRepository *repositories.TodoRepository
}

func NewTodoInsertUseCase(todoRepository *repositories.TodoRepository) *TodoInsertUseCase {
	return &TodoInsertUseCase{todoRepository: todoRepository}
}

func (uc *TodoInsertUseCase) Execute(request *requests.InsertTodoDto) (*entities.Todo, error) {

	todo := &entities.Todo{
		Title:       request.Title,
		Description: request.Description,
		IsCompleted: false,
	}

	if err := uc.todoRepository.Create(todo); err != nil {
		// c.Log.WithError(err).Error("failed to create address")
		return nil, appErrors.NewInternalException("no se pudo registrar el todo", err.Error())
	}

	return todo, nil
}

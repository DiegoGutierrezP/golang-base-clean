package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/application/usecases/todos"
)

type TodoController struct {
	todoListUseCase   *todos.TodoListUseCase
	todoInsertUseCase *todos.TodoInsertUseCase
}

func NewTodoController(
	todoListUseCase *todos.TodoListUseCase,
	todoInsertUseCase *todos.TodoInsertUseCase,
) *TodoController {
	return &TodoController{
		todoListUseCase:   todoListUseCase,
		todoInsertUseCase: todoInsertUseCase,
	}
}

func (ctrl *TodoController) GetAll(c *gin.Context) {
	records, err := ctrl.todoListUseCase.Execute()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "error al obtener todos",
		})
		return
	}
	c.JSON(http.StatusOK, responses.ApiResponse{
		Data: records,
	})
}

func (ctrl *TodoController) Register(c *gin.Context) {
	var insertTodo requests.InsertTodoDto

	if err := c.ShouldBindJSON(&insertTodo); err != nil {
		c.Error(appErrors.NewBadRequestException("datos inválidos", err.Error()))
		return
	}

	todo, err := ctrl.todoInsertUseCase.Execute(&insertTodo)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, responses.ApiResponse{
		Message: "todo registrado correctamente",
		Data:    todo,
	})
}

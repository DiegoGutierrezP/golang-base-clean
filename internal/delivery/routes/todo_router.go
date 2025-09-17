package routes

import (
	"msa-auth-mfa/internal/application/usecases/todos"
	"msa-auth-mfa/internal/delivery/controllers"
	"msa-auth-mfa/internal/infrastructure/repositories"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TodoRouter struct {
	Router  *gin.Engine
	BaseUrl string
	DB      *gorm.DB
}

func NewTodoRouter(router *gin.Engine, baseUrl string, db *gorm.DB) *TodoRouter {
	return &TodoRouter{
		Router:  router,
		BaseUrl: baseUrl,
		DB:      db,
	}
}

func (r *TodoRouter) Setup() {
	// dependencies
	todoRepo := repositories.NewTodoRepository(r.DB)

	todoListUseCase := todos.NewTodoListUseCase(todoRepo)
	todoInsertUseCase := todos.NewTodoInsertUseCase(todoRepo)

	todoController := controllers.NewTodoController(todoListUseCase, todoInsertUseCase)

	r.registerRoutes(todoController)

}

func (r *TodoRouter) registerRoutes(todoController *controllers.TodoController) {
	{
		gr := r.Router.Group(r.BaseUrl)

		gr.GET("/", todoController.GetAll)
		gr.POST("/", todoController.Register)
	}
}

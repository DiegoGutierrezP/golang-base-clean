package routes

import (
	todos "msa-auth-mfa/internal/application/usecases/todos"
	controllers "msa-auth-mfa/internal/delivery/controllers"
	repositories "msa-auth-mfa/internal/infrastructure/repositories"

	gin "github.com/gin-gonic/gin"
	gorm "gorm.io/gorm"
)

type TodoRouter struct {
	Router *gin.RouterGroup
	DB     *gorm.DB
}

func NewTodoRouter(router *gin.RouterGroup, baseUrl string, db *gorm.DB) *TodoRouter {
	return &TodoRouter{
		Router: router.Group(baseUrl),
		DB:     db,
	}
}

func (r *TodoRouter) Setup() {
	todoRepo := repositories.NewTodoRepository(r.DB)

	todoListUseCase := todos.NewTodoListUseCase(todoRepo)
	todoInsertUseCase := todos.NewTodoInsertUseCase(todoRepo)

	todoController := controllers.NewTodoController(todoListUseCase, todoInsertUseCase)

	r.registerRoutes(todoController)
}

func (r *TodoRouter) registerRoutes(todoController *controllers.TodoController) {
	r.Router.GET("/", todoController.GetAll)
	r.Router.POST("/", todoController.Register)
}

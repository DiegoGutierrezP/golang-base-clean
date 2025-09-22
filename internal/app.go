package internal

import (
	"fmt"
	"msa-auth-mfa/internal/config"
	"msa-auth-mfa/internal/delivery/middleware"
	"msa-auth-mfa/internal/delivery/routes"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	Prefix string
	DB     *gorm.DB
	Server *gin.Engine
	Config config.Config
}

func Bootstrap(config BootstrapConfig) {
	config.Server.Use(middleware.ErrorHandler())
	api := config.Server.Group(config.Prefix)

	routes.NewHealthRouter(api, "/v1/health").Setup()
	routes.NewTodoRouter(api, "/v1/todos", config.DB).Setup()
	routes.NewAuthRouter(api, "/v1/auth", config.DB, config.Config.Calimaco).Setup()

	serverUrl := fmt.Sprintf(":%d", config.Config.Server.Port)
	config.Server.Run(serverUrl)
}

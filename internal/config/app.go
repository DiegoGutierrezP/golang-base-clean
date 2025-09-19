package config

import (
	"fmt"
	"msa-auth-mfa/internal/delivery/middleware"
	"msa-auth-mfa/internal/delivery/routes"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	Prefix string
	DB     *gorm.DB
	App    *gin.Engine
	Config Config
}

func Bootstrap(config BootstrapConfig) {
	config.App.Use(middleware.ErrorHandler())
	api := config.App.Group(config.Prefix)

	routes.NewHealthRouter(api, "/v1/health").Setup()
	routes.NewTodoRouter(api, "/v1/todos", config.DB).Setup()

	serverUrl := fmt.Sprintf(":%d", config.Config.Server.Port)
	config.App.Run(serverUrl)
}

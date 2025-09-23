package internal

import (
	"fmt"
	"msa-auth-mfa/internal/config"
	"msa-auth-mfa/internal/delivery/middleware"
	"msa-auth-mfa/internal/delivery/routes"
	"msa-auth-mfa/internal/infrastructure/cache"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	Prefix string
	DB     *gorm.DB
	Server *gin.Engine
	Redis  *cache.RedisCache
	Config config.Config
}

func Bootstrap(bc BootstrapConfig) {
	bc.Server.Use(middleware.ErrorHandler())
	api := bc.Server.Group(bc.Prefix)

	routes.NewHealthRouter(api, "/v1/health").Setup()
	routes.NewTodoRouter(api, "/v1/todos", bc.DB).Setup()
	routes.NewAuthRouter(api, "/v1/auth", bc.DB, bc.Redis, bc.Config.Calimaco).Setup()

	serverUrl := fmt.Sprintf(":%d", bc.Config.Server.Port)
	bc.Server.Run(serverUrl)
}

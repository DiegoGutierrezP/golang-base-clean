package config

import (
	"fmt"
	"log"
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
	routes.NewRulerRouter(api, "/v1/ruler/blacklist", config.Config.RulerEngine.Host, config.Config.RulerEngine.Grpc).Setup()

	for _, ri := range config.App.Routes() {
		log.Printf("endpoint %s %s -> %s", ri.Method, ri.Path, ri.Handler)
	}
	serverUrl := fmt.Sprintf(":%d", config.Config.Server.Port)

	log.Printf("\033[32mServidor REST corriendo en puerto: %d\033[0m", config.Config.Server.Port)
	log.Printf("\033[33mServidor GRPC configurado para apuntar a %s:%d\n", config.Config.RulerEngine.Host, config.Config.RulerEngine.Grpc)
	config.App.Run(serverUrl)
}

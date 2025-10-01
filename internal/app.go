package internal

import (
	"fmt"
	"log"
	"msa-auth-mfa/internal/application/validations"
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

	validations.Register()
	routes.NewHealthRouter(api, "/v1/health").Setup()
	routes.NewAuthRouter(api, "/v1/auth", bc.DB, bc.Redis, &bc.Config).Setup()
	routes.NewMfaRouter(api, "/v1/mfa", bc.DB, bc.Redis, &bc.Config).Setup()

	routes.NewRulerRouter(api, "/v1/ruler/blacklist", bc.Config.RulerEngine.Host, bc.Config.RulerEngine.Grpc).Setup()

	for _, ri := range bc.Server.Routes() {
		log.Printf("endpoint %s %s -> %s", ri.Method, ri.Path, ri.Handler)
	}

	log.Printf("\033[32mServidor REST corriendo en puerto: %d\033[0m", bc.Config.Server.Port)
	log.Printf("\033[33mServidor GRPC configurado para apuntar a %s:%d\n", bc.Config.RulerEngine.Host, bc.Config.RulerEngine.Grpc)

	serverUrl := fmt.Sprintf(":%d", bc.Config.Server.Port)
	bc.Server.Run(serverUrl)
}

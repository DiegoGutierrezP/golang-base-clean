// @title Auth MFA API
// @version 1.0
// @description API para autenticación multifactor
// @BasePath /mfa-core
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

package main

import (
	"fmt"
	"log"
	"msa-auth-mfa/internal/application"
	"msa-auth-mfa/internal/config"
	"msa-auth-mfa/internal/delivery"
	"msa-auth-mfa/internal/delivery/routes"
	"msa-auth-mfa/internal/infrastructure"
	grpccli "msa-auth-mfa/internal/infrastructure/grpc"

	"github.com/gin-gonic/gin"
	"go.uber.org/dig"
	"go.uber.org/zap"

	_ "msa-auth-mfa/cmd/docs"

	_ "github.com/swaggo/files"
	_ "github.com/swaggo/gin-swagger"
)

func main() {
	container := buildContainer()

	err := container.Invoke(func(
		router *routes.Router,
		engine *gin.Engine,
		client *grpccli.RuleEngineClient,
		cfg *config.Config,
		logger *zap.Logger) error {

		// close grpc client connection
		defer client.Close()
		defer logger.Sync()

		router.Setup()

		serverUrl := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)

		log.Printf("\033[32mServidor REST corriendo en: %s\033[0m", serverUrl)
		log.Printf("\033[33mServidor GRPC configurado para apuntar a %s:%d\n", cfg.RulerEngine.Host, cfg.RulerEngine.Grpc)

		return engine.Run(serverUrl)
	})

	if err != nil {
		log.Fatalf("Failed to start application: %v", err)
	}
}

func buildContainer() *dig.Container {
	container := dig.New()

	_ = container.Provide(func() *config.Config {
		return config.GetConfig()
	})

	_ = container.Provide(func(cfg *config.Config) *gin.Engine {
		gin.SetMode(cfg.Server.Env)
		return gin.New()
	})

	application.RegisterContainer(container)
	infrastructure.RegisterContainer(container)
	delivery.RegisterContainer(container)

	return container
}

package internal

import (
	"fmt"
	"log"
	"msa-auth-mfa/internal/application/validations"
	"msa-auth-mfa/internal/config"
	"msa-auth-mfa/internal/delivery/middleware"
	"msa-auth-mfa/internal/delivery/routes"
	"msa-auth-mfa/internal/infrastructure/cache"
	grpccli "msa-auth-mfa/internal/infrastructure/grpc"

	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	DB     *gorm.DB
	Server *gin.Engine
	Redis  *cache.RedisCache
	Config config.Config
}

func Bootstrap(bc BootstrapConfig) {

	bc.Server.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		return fmt.Sprintf("method=%s, uri=%s, status=%d latency=%s\n",
			param.Method,
			param.Path,
			param.StatusCode,
			param.Latency,
		)
	}))

	bc.Server.Use(middleware.ErrorHandler())

	api := bc.Server.Group("mfa-core")

	// Initialize GRPC clients
	ruleEngineClient, _ := grpccli.NewRuleEngineClient(&bc.Config)
	defer ruleEngineClient.Close()

	validations.Register()
	routes.NewHealthRouter(api, "/v1/health", &bc.Config).Setup()
	routes.NewAuthRouter(api, "/v1/auth", bc.DB, bc.Redis, &bc.Config, ruleEngineClient).Setup()
	routes.NewMfaRouter(api, "/v1/mfa", bc.DB, bc.Redis, &bc.Config).Setup()
	routes.NewRulerRouter(api, "/v1/ruler", &bc.Config, ruleEngineClient).Setup()

	bc.Server.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	for _, ri := range bc.Server.Routes() {
		log.Printf("endpoint %s %s -> %s", ri.Method, ri.Path, ri.Handler)
	}

	serverUrl := fmt.Sprintf("%s:%d", bc.Config.Server.Host, bc.Config.Server.Port)

	log.Printf("\033[32mServidor REST corriendo en: %s\033[0m", serverUrl)
	log.Printf("\033[33mServidor GRPC configurado para apuntar a %s:%d\n", bc.Config.RulerEngine.Host, bc.Config.RulerEngine.Grpc)

	bc.Server.Run(serverUrl)

}

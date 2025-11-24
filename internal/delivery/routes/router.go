package routes

import (
	"fmt"
	"log"
	"msa-auth-mfa/internal/application/validations"
	"msa-auth-mfa/internal/delivery/middleware"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/dig"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Router struct {
	Engine       *gin.Engine
	HealthRouter *HealthRouter
	AuthRouter   *AuthRouter
	MfaRouter    *MfaRouter
	RulerRouter  *RulerRouter
	Logger       *zap.Logger
	Db           *gorm.DB
}

type RouterParams struct {
	dig.In

	Engine       *gin.Engine
	HealthRouter *HealthRouter
	AuthRouter   *AuthRouter
	MfaRouter    *MfaRouter
	RulerRouter  *RulerRouter
	Logger       *zap.Logger
	Db           *gorm.DB
}

func NewRouter(p RouterParams) *Router {
	return &Router{
		Engine:       p.Engine,
		HealthRouter: p.HealthRouter,
		AuthRouter:   p.AuthRouter,
		MfaRouter:    p.MfaRouter,
		RulerRouter:  p.RulerRouter,
		Logger:       p.Logger,
		Db:           p.Db,
	}
}

func (r *Router) Setup() {
	r.Engine.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		return fmt.Sprintf("method=%s, uri=%s, status=%d latency=%s\n",
			param.Method,
			param.Path,
			param.StatusCode,
			param.Latency,
		)
	}))

	// order of middlewares is important!
	r.Engine.Use(gin.Recovery())
	r.Engine.Use(middleware.ApiLogger(r.Logger, r.Db))
	r.Engine.Use(middleware.ErrorHandler(r.Logger))

	// Middleware de CORS
	r.Engine.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"*"}, // Permitir todos los headers
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	if err := r.Engine.SetTrustedProxies(nil); err != nil {
		log.Fatalf("error configurando trusted proxies: %v", err)
	}

	validations.Register()

	basePath := r.Engine.Group("/mfa-core")

	r.HealthRouter.Register(basePath)
	r.AuthRouter.Register(basePath)
	r.MfaRouter.Register(basePath)

	r.Engine.Static("/swagger-assets", "./cmd/docs/final_version")
	r.Engine.StaticFile("/swagger.yaml", "./cmd/docs/final_version/swagger.yaml")

	r.Engine.GET("/swagger/*any", ginSwagger.WrapHandler(
		swaggerfiles.Handler,
		ginSwagger.URL("/swagger-assets/swagger.yaml"),
	))

	r.Engine.StaticFile("/swagger_aws.yaml", "./cmd/docs/final_version/swagger_aws.yaml")

	r.Engine.GET("/swagger_aws/*any", ginSwagger.WrapHandler(
		swaggerfiles.Handler,
		ginSwagger.URL("/swagger-assets/swagger_aws.yaml"),
	))
}

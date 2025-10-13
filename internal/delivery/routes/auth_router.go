package routes

import (
	"msa-auth-mfa/internal/application/usecases/auth"
	"msa-auth-mfa/internal/application/usecases/mfa"
	"msa-auth-mfa/internal/config"
	"msa-auth-mfa/internal/delivery/controllers"
	"msa-auth-mfa/internal/infrastructure/cache"
	"msa-auth-mfa/internal/infrastructure/gateways"
	"msa-auth-mfa/internal/infrastructure/repositories"
	"msa-auth-mfa/internal/infrastructure/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AuthRouter struct {
	Router *gin.RouterGroup
	DB     *gorm.DB
	Redis  *cache.RedisCache
	Config *config.Config
}

func NewAuthRouter(router *gin.RouterGroup, baseUrl string, db *gorm.DB, redis *cache.RedisCache, config *config.Config) *AuthRouter {
	return &AuthRouter{
		Router: router.Group(baseUrl),
		DB:     db,
		Redis:  redis,
		Config: config,
	}
}

func (r *AuthRouter) Setup() {
	userRepository := repositories.NewUserRepository(r.DB)
	challengeRepository := repositories.NewChallengeRepository(r.DB)

	calimacoGateway := gateways.NewCalimacoGateway(r.Config)

	intermaxService := services.NewIntermaxService(r.Config)
	mailService := services.NewMailService(r.Config)
	mfaService := services.NewMfaService(r.Redis, intermaxService, mailService, r.Config)
	authService := services.NewAuthService(r.Config)

	mfaChallengeUseCase := mfa.NewMfaChallengeBySessionUseCase(calimacoGateway, mfaService, userRepository, challengeRepository)
	authLoginUseCase := auth.NewAuthLoginUseCase(calimacoGateway, authService, userRepository, mfaChallengeUseCase)

	authController := controllers.NewAuthController(authLoginUseCase)

	r.registerRoutes(authController)
}

func (r *AuthRouter) registerRoutes(authController *controllers.AuthController) {
	r.Router.POST("/login", authController.Login)
}

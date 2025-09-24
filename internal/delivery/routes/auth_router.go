package routes

import (
	"msa-auth-mfa/internal/application/usecases/auth"
	"msa-auth-mfa/internal/config"
	"msa-auth-mfa/internal/delivery/controllers"
	"msa-auth-mfa/internal/infrastructure/cache"
	"msa-auth-mfa/internal/infrastructure/gateways"
	"msa-auth-mfa/internal/infrastructure/repositories"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AuthRouter struct {
	Router         *gin.RouterGroup
	DB             *gorm.DB
	Redis          *cache.RedisCache
	CalimacoConfig *config.Calimaco
}

func NewAuthRouter(router *gin.RouterGroup, baseUrl string, db *gorm.DB, redis *cache.RedisCache, calimacoConfig *config.Calimaco) *AuthRouter {
	return &AuthRouter{
		Router:         router.Group(baseUrl),
		DB:             db,
		CalimacoConfig: calimacoConfig,
		Redis:          redis,
	}
}

func (r *AuthRouter) Setup() {
	userRepository := repositories.NewUserRepository(r.DB)
	calimacoGateway := gateways.NewCalimacoGateway(r.CalimacoConfig.ApiUrl, r.CalimacoConfig.AuthApiUrl)

	authLoginUseCase := auth.NewAuthLoginUseCase(calimacoGateway, userRepository, r.Redis)
	mfaChallengeUseCase := auth.NewMfaChallengeUseCase(calimacoGateway, userRepository, r.Redis)
	mfaVerifyUseCase := auth.NewMfaVerifyUseCase(calimacoGateway, userRepository, r.Redis)

	authController := controllers.NewAuthController(authLoginUseCase, mfaChallengeUseCase, mfaVerifyUseCase)

	r.registerRoutes(authController)
}

func (r *AuthRouter) registerRoutes(authController *controllers.AuthController) {
	r.Router.POST("/login", authController.Login)
	r.Router.POST("/mfa/challenge", authController.MfaChallenge)
	r.Router.POST("/mfa/verify", authController.MfaVerify)
}

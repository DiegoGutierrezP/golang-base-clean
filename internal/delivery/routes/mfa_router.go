package routes

import (
	"msa-auth-mfa/internal/application/usecases/mfa"
	"msa-auth-mfa/internal/config"
	"msa-auth-mfa/internal/delivery/controllers"
	"msa-auth-mfa/internal/delivery/middleware"
	"msa-auth-mfa/internal/infrastructure/cache"
	"msa-auth-mfa/internal/infrastructure/gateways"
	"msa-auth-mfa/internal/infrastructure/repositories"
	"msa-auth-mfa/internal/infrastructure/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type MfaRouter struct {
	Router *gin.RouterGroup
	DB     *gorm.DB
	Redis  *cache.RedisCache
	Config *config.Config
}

func NewMfaRouter(router *gin.RouterGroup, baseUrl string, db *gorm.DB, redis *cache.RedisCache, config *config.Config) *MfaRouter {
	return &MfaRouter{
		Router: router.Group(baseUrl),
		DB:     db,
		Config: config,
		Redis:  redis,
	}
}

func (r *MfaRouter) Setup() {
	// Repositories
	userRepository := repositories.NewUserRepository(r.DB)
	userDeviceRepository := repositories.NewUserDeviceRepository(r.DB)
	challengeRepository := repositories.NewChallengeRepository(r.DB)

	// Gateways
	calimacoGateway := gateways.NewCalimacoGateway(r.Config)

	// Services
	intermaxService := services.NewIntermaxService(r.Config)
	mailService := services.NewMailService(r.Config)
	mfaChallengeService := services.NewMfaChallengeService(r.Redis, intermaxService, mailService, r.Config)
	tokenSignerService := services.NewTokenSignerService(r.Config)
	mfaDeviceService := services.NewMfaDeviceService(userDeviceRepository, r.Config)

	// UseCases
	mfaGenerateChallengeUseCase := mfa.NewMfaGenerateChallengeUseCase(calimacoGateway, mfaChallengeService, tokenSignerService, userRepository, challengeRepository)
	mfaVerifyChallengeUseCase := mfa.NewMfaVerifyChallengeUseCase(calimacoGateway, tokenSignerService, mfaChallengeService, mfaDeviceService, userRepository, challengeRepository)
	mfaValidateAuthorizationUseCase := mfa.NewMfaValidateAuthorizationUseCase(tokenSignerService)
	mfaConfigurationUseCase := mfa.NewMfaAConfigurationUseCase(calimacoGateway, userRepository)
	mfaDeviceTrustUseCase := mfa.NewMfaDeviceTrustUseCase(userDeviceRepository, userRepository)

	// Controllers
	mfaController := controllers.NewMfaController(mfaGenerateChallengeUseCase, mfaVerifyChallengeUseCase, mfaValidateAuthorizationUseCase, mfaConfigurationUseCase, mfaDeviceTrustUseCase)

	r.registerRoutes(mfaController, tokenSignerService)
}

func (r *MfaRouter) registerRoutes(mfaController *controllers.MfaController, tokenSignerService *services.TokenSignerService) {

	// middlewares
	// r.Router.Use(middleware.AuthMiddleware(tokenSignerService))

	authMiddleware := middleware.AuthMiddleware(tokenSignerService)

	// endpoints
	r.Router.POST("/challenge", mfaController.MfaGenerateChallenge)
	r.Router.POST("/challenge/verify", mfaController.MfaVerifyChallenge)

	r.Router.PATCH("/configuration", authMiddleware, mfaController.MfaConfiguration)
	r.Router.PATCH("/devices/trusted", authMiddleware, mfaController.MfaDevicesTrust)

	r.Router.POST("/validate-authorization", mfaController.MfaValidateAuthorization)
}

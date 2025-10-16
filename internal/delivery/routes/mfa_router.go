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
	challengeRepository := repositories.NewChallengeRepository(r.DB)

	// Gateways
	calimacoGateway := gateways.NewCalimacoGateway(r.Config)

	// Services
	intermaxService := services.NewIntermaxService(r.Config)
	mailService := services.NewMailService(r.Config)
	mfaChallengeService := services.NewMfaChallengeService(r.Redis, intermaxService, mailService, r.Config)
	tokenSignerService := services.NewTokenSignerService(r.Config)

	// UseCases
	mfaChallengeUseCase := mfa.NewMfaChallengeUseCase(calimacoGateway, mfaChallengeService, userRepository, challengeRepository)
	mfaChallengeBySessionUseCase := mfa.NewMfaChallengeBySessionUseCase(calimacoGateway, mfaChallengeService, userRepository, challengeRepository)
	mfaVerifyUseCase := mfa.NewMfaVerifyUseCase(calimacoGateway, tokenSignerService, mfaChallengeService, userRepository, challengeRepository)
	mfaValidateAuthorizationUseCase := mfa.NewMfaValidateAuthorizationUseCase(tokenSignerService)
	mfaActivatedUseCase := mfa.NewMfaActivatedUseCase(calimacoGateway, userRepository)

	// Controllers
	mfaController := controllers.NewMfaController(mfaChallengeUseCase, mfaChallengeBySessionUseCase, mfaVerifyUseCase, mfaValidateAuthorizationUseCase, mfaActivatedUseCase)

	r.registerRoutes(mfaController, tokenSignerService)
}

func (r *MfaRouter) registerRoutes(mfaController *controllers.MfaController, tokenSignerService *services.TokenSignerService) {

	// middlewares
	r.Router.Use(middleware.AuthMiddleware(tokenSignerService))

	// endpoints
	r.Router.POST("/challenge", mfaController.MfaChallenge)
	r.Router.POST("/verify", mfaController.MfaVerify)
	r.Router.POST("/activated", mfaController.MfaActivated)
	r.Router.POST("/validate-authorization", mfaController.MfaValidateAuthorization)
}

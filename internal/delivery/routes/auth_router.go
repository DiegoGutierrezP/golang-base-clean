package routes

import (
	"msa-auth-mfa/internal/application/usecases/auth"
	"msa-auth-mfa/internal/application/usecases/mfa"
	"msa-auth-mfa/internal/config"
	"msa-auth-mfa/internal/delivery/controllers"
	"msa-auth-mfa/internal/infrastructure/cache"
	"msa-auth-mfa/internal/infrastructure/gateways"
	grpccli "msa-auth-mfa/internal/infrastructure/grpc"
	"msa-auth-mfa/internal/infrastructure/repositories"
	"msa-auth-mfa/internal/infrastructure/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AuthRouter struct {
	Router           *gin.RouterGroup
	DB               *gorm.DB
	Redis            *cache.RedisCache
	Config           *config.Config
	RuleEngineClient *grpccli.RuleEngineClient
}

func NewAuthRouter(router *gin.RouterGroup, baseUrl string, db *gorm.DB, redis *cache.RedisCache, config *config.Config, ruleEngineClient *grpccli.RuleEngineClient) *AuthRouter {
	return &AuthRouter{
		Router:           router.Group(baseUrl),
		DB:               db,
		Redis:            redis,
		Config:           config,
		RuleEngineClient: ruleEngineClient,
	}
}

func (r *AuthRouter) Setup() {
	userRepository := repositories.NewUserRepository(r.DB)
	userDeviceRepository := repositories.NewUserDeviceRepository(r.DB)
	challengeRepository := repositories.NewChallengeRepository(r.DB)

	calimacoGateway := gateways.NewCalimacoGateway(r.Config)

	intermaxService := services.NewIntermaxService(r.Config)
	mailService := services.NewMailService(r.Config)
	mfaChallengeService := services.NewMfaChallengeService(r.Redis, intermaxService, mailService, r.Config)
	tokenSignerService := services.NewTokenSignerService(r.Config)
	mfaDeviceService := services.NewMfaDeviceService(userDeviceRepository, r.Config)

	mfaGenerateChallengeUseCase := mfa.NewMfaGenerateChallengeUseCase(calimacoGateway, mfaChallengeService, tokenSignerService, userRepository, challengeRepository)
	authLoginUseCase := auth.NewAuthLoginUseCase(calimacoGateway, tokenSignerService, mfaDeviceService, userRepository, mfaGenerateChallengeUseCase, r.RuleEngineClient)

	authController := controllers.NewAuthController(authLoginUseCase)

	r.registerRoutes(authController)
}

func (r *AuthRouter) registerRoutes(authController *controllers.AuthController) {
	r.Router.POST("/login", authController.Login)
}

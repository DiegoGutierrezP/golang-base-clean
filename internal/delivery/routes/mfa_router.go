package routes

import (
	"msa-auth-mfa/internal/application/usecases/mfa"
	"msa-auth-mfa/internal/config"
	"msa-auth-mfa/internal/delivery/controllers"
	"msa-auth-mfa/internal/infrastructure/cache"
	"msa-auth-mfa/internal/infrastructure/gateways"
	"msa-auth-mfa/internal/infrastructure/repositories"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type MfaRouter struct {
	Router         *gin.RouterGroup
	DB             *gorm.DB
	Redis          *cache.RedisCache
	CalimacoConfig *config.Calimaco
}

func NewMfaRouter(router *gin.RouterGroup, baseUrl string, db *gorm.DB, redis *cache.RedisCache, calimacoConfig *config.Calimaco) *MfaRouter {
	return &MfaRouter{
		Router:         router.Group(baseUrl),
		DB:             db,
		CalimacoConfig: calimacoConfig,
		Redis:          redis,
	}
}

func (r *MfaRouter) Setup() {
	userRepository := repositories.NewUserRepository(r.DB)
	challengeRepository := repositories.NewChallengeRepository(r.DB)
	calimacoGateway := gateways.NewCalimacoGateway(r.CalimacoConfig.ApiUrl, r.CalimacoConfig.AuthApiUrl)

	mfaChallengeUseCase := mfa.NewMfaChallengeUseCase(calimacoGateway, userRepository, challengeRepository, r.Redis)
	mfaChallengeBySessionUseCase := mfa.NewMfaChallengeBySessionUseCase(calimacoGateway, userRepository, challengeRepository, r.Redis)
	mfaVerifyUseCase := mfa.NewMfaVerifyUseCase(calimacoGateway, userRepository, r.Redis)

	mfaController := controllers.NewMfaController(mfaChallengeUseCase, mfaChallengeBySessionUseCase, mfaVerifyUseCase)

	r.registerRoutes(mfaController)
}

func (r *MfaRouter) registerRoutes(mfaController *controllers.MfaController) {
	r.Router.POST("/challenge", mfaController.MfaChallenge)
	r.Router.POST("/verify", mfaController.MfaVerify)
}

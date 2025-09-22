package routes

import (
	"msa-auth-mfa/internal/application/usecases/auth"
	"msa-auth-mfa/internal/config"
	"msa-auth-mfa/internal/delivery/controllers"
	"msa-auth-mfa/internal/infrastructure/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AuthRouter struct {
	Router         *gin.RouterGroup
	DB             *gorm.DB
	CalimacoConfig *config.Calimaco
}

func NewAuthRouter(router *gin.RouterGroup, baseUrl string, db *gorm.DB, calimacoConfig *config.Calimaco) *AuthRouter {
	return &AuthRouter{
		Router:         router.Group(baseUrl),
		DB:             db,
		CalimacoConfig: calimacoConfig,
	}
}

func (r *AuthRouter) Setup() {
	calimacoService := services.NewCalimacoService(r.CalimacoConfig.AuthApi)

	authLoginUseCase := auth.NewAuthLoginUseCase(calimacoService)

	authController := controllers.NewAuthController(authLoginUseCase)

	r.registerRoutes(authController)
}

func (r *AuthRouter) registerRoutes(authController *controllers.AuthController) {
	r.Router.POST("/login", authController.Login)
}

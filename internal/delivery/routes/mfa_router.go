package routes

import (
	"msa-auth-mfa/internal/delivery/controllers"
	"msa-auth-mfa/internal/delivery/middleware"
	"msa-auth-mfa/internal/infrastructure/services"

	"github.com/gin-gonic/gin"
)

type MfaRouter struct {
	MfaController      *controllers.MfaController
	TokenSignerService *services.TokenSignerService
}

func NewMfaRouter(mfaController *controllers.MfaController, tokenSignerService *services.TokenSignerService) *MfaRouter {
	return &MfaRouter{
		MfaController:      mfaController,
		TokenSignerService: tokenSignerService,
	}
}

func (r *MfaRouter) Register(router gin.IRouter) {

	// middlewares
	// r.Router.Use(middleware.AuthMiddleware(tokenSignerService))

	authMiddleware := middleware.AuthMiddleware(r.TokenSignerService)
	mfaAuthMiddleware := middleware.MfaAuthMiddleware(r.TokenSignerService)

	mfaGroup := router.Group("/v1/mfa")
	{
		mfaGroup.POST("/challenge", r.MfaController.MfaGenerateChallenge)
		mfaGroup.POST("/challenge/verify", r.MfaController.MfaVerifyChallenge)

		mfaGroup.GET("/configuration", authMiddleware, r.MfaController.MfaGetConfiguration)
		mfaGroup.PATCH("/configuration", authMiddleware, r.MfaController.MfaConfiguration)

		mfaGroup.PATCH("/devices/trusted", authMiddleware, r.MfaController.MfaDevicesTrust)

		mfaGroup.POST("/validate-authorization", mfaAuthMiddleware, r.MfaController.MfaValidateAuthorization)
	}

}

package routes

import (
	"msa-auth-mfa/internal/delivery/controllers"

	"github.com/gin-gonic/gin"
)

type AuthRouter struct {
	AuthController *controllers.AuthController
}

func NewAuthRouter(authController *controllers.AuthController) *AuthRouter {
	return &AuthRouter{
		AuthController: authController,
	}
}

func (r *AuthRouter) Register(router gin.IRouter) {
	authGroup := router.Group("/v1/auth")
	{
		authGroup.POST("/login", r.AuthController.Login)
	}
}

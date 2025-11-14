package routes

import (
	controllers "msa-auth-mfa/internal/delivery/controllers"

	"github.com/gin-gonic/gin"
)

type RulerRouter struct {
	RulerController *controllers.RulerController
}

func NewRulerRouter(rulerController *controllers.RulerController) *RulerRouter {
	return &RulerRouter{
		RulerController: rulerController,
	}
}

func (r *RulerRouter) Register(router gin.IRouter) {
	rulerGroup := router.Group("/v1/ruler")
	{
		rulerGroup.GET("/health", r.RulerController.Health)
		rulerGroup.GET("/:ip/:user/:device", r.RulerController.EvaluateUser)
	}
}

package routes

import (
	"msa-auth-mfa/internal/delivery/controllers"

	"github.com/gin-gonic/gin"
)

type HealthRouter struct {
	HealthController *controllers.HealthController
}

func NewHealthRouter(healthController *controllers.HealthController) *HealthRouter {
	return &HealthRouter{
		HealthController: healthController,
	}
}

func (r *HealthRouter) Register(router gin.IRouter) {
	router.GET("/v1/health", r.HealthController.Health)
}

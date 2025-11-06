package routes

import (
	"msa-auth-mfa/internal/config"
	"msa-auth-mfa/internal/delivery/controllers"

	"github.com/gin-gonic/gin"
)

type HealthRouter struct {
	Router *gin.RouterGroup
	Config *config.Config
}

func NewHealthRouter(router *gin.RouterGroup, baseUrl string, config *config.Config) *HealthRouter {
	return &HealthRouter{
		Router: router.Group(baseUrl),
		Config: config,
	}
}

func (r *HealthRouter) Setup() {

	healthController := controllers.NewHealthController(r.Config)

	r.registerRoutes(healthController)
}

func (r *HealthRouter) registerRoutes(healthController *controllers.HealthController) {
	r.Router.GET("", healthController.Health)
}

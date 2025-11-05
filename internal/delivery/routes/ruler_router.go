package routes

import (
	controllers "msa-auth-mfa/internal/delivery/controllers"

	"github.com/gin-gonic/gin"
)

type RulerRouter struct {
	Router *gin.RouterGroup
	Host   string
	Port   int
}

func NewRulerRouter(router *gin.RouterGroup, baseUrl string, host string, port int) *RulerRouter {
	return &RulerRouter{
		Router: router.Group(baseUrl),
		Host:   host,
		Port:   port,
	}
}

func (r *RulerRouter) Setup() {
	healthCtrl := controllers.NewHealthController(r.Host, r.Port)
	rulerCtrl := controllers.NewRulerController(r.Host, r.Port)

	r.Router.GET("/health", healthCtrl.Check)
	r.Router.GET("/:ip/:user/:device", rulerCtrl.Ruler)
}

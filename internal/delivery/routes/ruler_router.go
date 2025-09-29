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
	reglaCtrl := controllers.NewRulerController(r.Host, r.Port)
	r.Router.GET("/:ip_address/:ip_user", reglaCtrl.Blacklist)
}

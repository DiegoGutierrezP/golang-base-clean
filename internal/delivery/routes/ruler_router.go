package routes

import (
	controllers "msa-auth-mfa/internal/delivery/controllers"

	"github.com/gin-gonic/gin"
)

type ReglaRouter struct {
	Router *gin.RouterGroup
	Host   string
	Port   int
}

func NewRulerRouter(router *gin.RouterGroup, baseUrl string, host string, port int) *ReglaRouter {
	return &ReglaRouter{
		Router: router.Group(baseUrl),
		Host:   host,
		Port:   port,
	}
}

func (r *ReglaRouter) Setup() {
	reglaCtrl := controllers.NewReglaController(r.Host, r.Port)
	r.Router.GET("/:usuarioId/:accion", reglaCtrl.Validar)
}

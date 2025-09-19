package routes

import (
	"msa-auth-mfa/internal/delivery/controllers"

	"github.com/gin-gonic/gin"
)

type HelloRouter struct {
	Router *gin.RouterGroup
	Host   string
	Port   int
}

func NewHelloRouter(router *gin.RouterGroup, baseUrl string, host string, port int) *HelloRouter {
	return &HelloRouter{
		Router: router.Group(baseUrl),
		Host:   host,
		Port:   port,
	}
}

func (r *HelloRouter) Setup() {
	helloCtrl := controllers.NewHelloController(r.Host, r.Port)
	r.Router.GET("/:name", helloCtrl.GetHello)
}

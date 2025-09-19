package routes

import (
	"msa-auth-mfa/internal/delivery/controllers"

	"github.com/gin-gonic/gin"
)

type TimeRouter struct {
	Router *gin.RouterGroup
	Host   string
	Port   int
}

func NewTimeRouter(router *gin.RouterGroup, baseUrl string, host string, port int) *TimeRouter {
	return &TimeRouter{
		Router: router.Group(baseUrl),
		Host:   host,
		Port:   port,
	}
}

func (r *TimeRouter) Setup() {
	timeCtrl := controllers.NewTimeController(r.Host, r.Port)
	r.Router.GET("/", timeCtrl.GetTime)
}

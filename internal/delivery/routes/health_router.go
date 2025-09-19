package routes

import (
	gin "github.com/gin-gonic/gin"
)

type HealthRouter struct {
	Router *gin.RouterGroup
}

func NewHealthRouter(router *gin.RouterGroup, baseUrl string) *HealthRouter {
	return &HealthRouter{
		Router: router.Group(baseUrl),
	}
}

func (r *HealthRouter) Setup() {
	r.registerRoutes()
}

func (r *HealthRouter) registerRoutes() {
	r.Router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "oka",
		})
	})
}

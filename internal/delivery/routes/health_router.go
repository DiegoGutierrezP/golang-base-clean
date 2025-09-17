package routes

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type HealthRouter struct {
	Router  *gin.Engine
	BaseUrl string
	DB      *gorm.DB
}

func NewHealthRouter(router *gin.Engine, baseUrl string, db *gorm.DB) *HealthRouter {
	return &HealthRouter{
		Router:  router,
		BaseUrl: baseUrl,
		DB:      db,
	}
}

func (r *HealthRouter) Setup() {
	r.registerRoutes()
}

func (r *HealthRouter) registerRoutes() {
	{
		gr := r.Router.Group(r.BaseUrl)

		gr.GET("/", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "oka",
			})
		})

		gr.GET("/db", func(c *gin.Context) {
			sqlDB, err := r.DB.DB()
			if err != nil {
				c.JSON(500, gin.H{"status": "error", "error": err.Error()})
				return
			}

			if err := sqlDB.Ping(); err != nil {
				c.JSON(500, gin.H{"status": "database not reachable"})
				return
			}

			c.JSON(200, gin.H{"status": "database connected"})
		})
	}
}

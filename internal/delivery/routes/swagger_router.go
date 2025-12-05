package routes

import (
	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func RegisterSwaggerRoutes(engine *gin.Engine) {
	engine.Static("/swagger-assets", "./cmd/docs/final_version")
	engine.StaticFile("/swagger.yaml", "./cmd/docs/final_version/swagger.yaml")

	engine.GET("/swagger/*any", ginSwagger.WrapHandler(
		swaggerfiles.Handler,
		ginSwagger.URL("/swagger-assets/swagger.yaml"),
	))
}

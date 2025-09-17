package config

import (
	"log"

	"github.com/gin-gonic/gin"
)

func NewGinServer(conf *Config) *gin.Engine {
	routerApp := gin.New()

	gin.DebugPrintRouteFunc = func(httpMethod, absolutePath, handlerName string, nuHandlers int) {
		log.Printf("endpoint %v %v %v %v\n", httpMethod, absolutePath, handlerName, nuHandlers)
	}

	return routerApp
}

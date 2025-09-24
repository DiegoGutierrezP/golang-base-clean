package config

import (
	"log"
	"strings"

	"github.com/gin-gonic/gin"
)

func NewGinServer(conf Config) *gin.Engine {

	switch strings.ToLower(conf.Server.Env) {
	case "produccion":
		gin.SetMode(gin.ReleaseMode)
	case "test":
		gin.SetMode(gin.TestMode)
	default:
		gin.SetMode(gin.DebugMode)
	}

	gin.SetMode(gin.ReleaseMode)

	routerApp := gin.New()

	if err := routerApp.SetTrustedProxies([]string{}); err != nil {
		log.Fatalf("error configurando trusted proxies: %v", err)
	}

	routerApp.Use(gin.Recovery())
	log.Printf("\033[32mGin está corriendo en modo: %s", gin.Mode())
	return routerApp
}

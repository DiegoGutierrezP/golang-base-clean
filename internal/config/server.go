package config

import (
	"log"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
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

	if err := routerApp.SetTrustedProxies(nil); err != nil {
		log.Fatalf("error configurando trusted proxies: %v", err)
	}

	// if err := routerApp.SetTrustedProxies([]string{}); err != nil {
	// 	log.Fatalf("error configurando trusted proxies: %v", err)
	// }

	// Middleware de recuperación ante pánico
	routerApp.Use(gin.Recovery())

	// Middleware de CORS
	routerApp.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"*"}, // Permitir todos los headers
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	log.Printf("\033[32mGin está corriendo en modo: %s", gin.Mode())
	return routerApp
}

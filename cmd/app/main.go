// @title Auth MFA API
// @version 1.0
// @description API para autenticación multifactor
// @host localhost:3090
// @BasePath /mfa-core

package main

import (
	app "msa-auth-mfa/internal"
	"msa-auth-mfa/internal/config"

	"msa-auth-mfa/internal/infrastructure/cache"
	"msa-auth-mfa/internal/infrastructure/database"

	_ "msa-auth-mfa/cmd/docs"

	_ "github.com/swaggo/files"
	_ "github.com/swaggo/gin-swagger"
)

func main() {
	cfg := config.GetConfig()
	server := config.NewGinServer(cfg)

	db := database.NewDatabase(&cfg)
	redis := cache.NewRedisCache(cfg)

	app.Bootstrap(app.BootstrapConfig{
		DB:     db,
		Server: server,
		Config: cfg,
		Redis:  redis,
	})
}

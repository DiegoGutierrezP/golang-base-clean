package main

import (
	app "msa-auth-mfa/internal"
	"msa-auth-mfa/internal/config"

	"msa-auth-mfa/internal/infrastructure/cache"
	"msa-auth-mfa/internal/infrastructure/database"
)

func main() {
	cfg := config.GetConfig()
	server := config.NewGinServer(cfg)

	db := database.NewDatabase(&cfg)
	redis := cache.NewRedisCache(cfg)

	prefix := "mfa-core"

	app.Bootstrap(app.BootstrapConfig{
		Prefix: prefix,
		DB:     db,
		Server: server,
		Config: cfg,
		Redis:  redis,
	})
}

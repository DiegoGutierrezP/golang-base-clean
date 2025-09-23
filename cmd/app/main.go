package main

import (
	"msa-auth-mfa/internal/config"
)

func main() {
	cfg := config.GetConfig()
	// db := config.NewDatabase(cfg)
	app := config.NewGinServer(cfg)
	prefix := "ms-mfa"

	config.Bootstrap(config.BootstrapConfig{
		// DB:     db,
		Prefix: prefix,
		App:    app,
		Config: cfg,
	})
}

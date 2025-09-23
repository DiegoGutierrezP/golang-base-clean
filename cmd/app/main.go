package main

import (
	"msa-auth-mfa/internal/config"
)

func main() {
	cfg := config.GetConfig()
	app := config.NewGinServer(cfg)
	prefix := "ms-mfa"

	config.Bootstrap(config.BootstrapConfig{
		Prefix: prefix,
		App:    app,
		Config: cfg,
	})
}

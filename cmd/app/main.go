package main

import (
	fmt "fmt"
	config "msa-auth-mfa/internal/config"
)

func main() {
	cfg := config.GetConfig()
	// db := config.NewDatabase(cfg)
	app := config.NewGinServer(cfg)
	prefix := "ms-mfa"

	config.Bootstrap(config.BootstrapConfig{
		Prefix: prefix,
		// DB:     db,
		App:    app,
		Config: cfg,
	})

	fmt.Println("Servidor en puerto:", cfg.Server.Port)
}

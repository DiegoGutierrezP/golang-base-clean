package main

import (
	"fmt"
	app "msa-auth-mfa/internal"
	"msa-auth-mfa/internal/config"
)

func main() {
	cfg := config.GetConfig()
	// db := config.NewDatabase(cfg)
	server := config.NewGinServer(cfg)
	prefix := "ms-mfa"

	app.Bootstrap(app.BootstrapConfig{
		Prefix: prefix,
		// DB:     db,
		Server: server,
		Config: cfg,
	})

	fmt.Println("Servidor en puerto:", cfg.Server.Port)
}

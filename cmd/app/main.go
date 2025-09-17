package main

import (
	"fmt"
	"msa-auth-mfa/internal/config"
)

func main() {
	cfg := config.GetConfig()
	db := config.NewDatabase(cfg)
	app := config.NewGinServer(cfg)

	config.Bootstrap(&config.BootstrapConfig{
		DB:     db,
		App:    app,
		Config: cfg,
	})

	fmt.Println("Servidor en puerto:", cfg.Server.Port)
}

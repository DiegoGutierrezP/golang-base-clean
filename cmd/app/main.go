package main

import (
	"fmt"
	"log"
	"msa-auth-mfa/internal/config"
)

func main() {
	cfg := config.GetConfig()
	db := config.NewDatabase(cfg)
	app := config.NewGinServer(cfg)
	prefix := "ms-mfa"

	config.Bootstrap(config.BootstrapConfig{
		Prefix: prefix,
		DB:     db,
		App:    app,
		Config: cfg,
	})

	log.Printf("Servidor REST corriendo en puerto: %d\n", cfg.Server.Port)
	fmt.Printf("Cliente gRPC configurado para apuntar a %s:%d\n", cfg.Reglas.Host, cfg.Reglas.Grpc)
}

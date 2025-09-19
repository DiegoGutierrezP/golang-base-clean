package main

import (
	"fmt"
	"log"
	"msa-auth-mfa/internal/config"
	grpccli "msa-auth-mfa/internal/infrastructure/grpc"
)

func main() {
	cfg := config.GetConfig()
	app := config.NewGinServer(cfg)
	prefix := "ms-mfa"

	go func() {
		resp, err := grpccli.CallSayHello(cfg.Reglas.Host+fmt.Sprintf(":%d", cfg.Reglas.Grpc), "Edwin")
		if err != nil {
			log.Println("Error llamando gRPC:", err)
			return
		}
		log.Println("Respuesta desde at002-backend-reglas:", resp)
	}()

	config.Bootstrap(config.BootstrapConfig{
		Prefix: prefix,
		App:    app,
		Config: cfg,
	})

	fmt.Println("Servidor REST corriendo en puerto:", cfg.Server.Port)
}

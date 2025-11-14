package infrastructure

import (
	"msa-auth-mfa/internal/config"
	"msa-auth-mfa/internal/infrastructure/cache"
	"msa-auth-mfa/internal/infrastructure/database"
	"msa-auth-mfa/internal/infrastructure/gateways"
	grpccli "msa-auth-mfa/internal/infrastructure/grpc"
	"msa-auth-mfa/internal/infrastructure/repositories"
	"msa-auth-mfa/internal/infrastructure/services"

	"go.uber.org/dig"
)

func RegisterContainer(c *dig.Container) {

	_ = c.Provide(database.NewDatabase)

	_ = c.Provide(cache.NewRedisCache)
	_ = c.Provide(gateways.NewCalimacoGateway)
	_ = c.Provide(grpccli.NewRuleEngineClient)

	_ = c.Provide(func(cfg *config.Config) *grpccli.RuleEngineClient {
		ruleEngineClient, _ := grpccli.NewRuleEngineClient(cfg)
		return ruleEngineClient
	})

	_ = c.Provide(repositories.NewUserRepository)
	_ = c.Provide(repositories.NewUserDeviceRepository)
	_ = c.Provide(repositories.NewChallengeRepository)

	_ = c.Provide(services.NewIntermaxService)
	_ = c.Provide(services.NewMailService)
	_ = c.Provide(services.NewMfaChallengeService)
	_ = c.Provide(services.NewMfaDeviceService)
	_ = c.Provide(services.NewTokenSignerService)
}

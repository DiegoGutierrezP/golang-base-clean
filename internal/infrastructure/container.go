package infrastructure

import (
	"msa-auth-mfa/internal/config"
	"msa-auth-mfa/internal/infrastructure/cache"
	"msa-auth-mfa/internal/infrastructure/database"
	"msa-auth-mfa/internal/infrastructure/gateways"
	grpccli "msa-auth-mfa/internal/infrastructure/grpc"
	"msa-auth-mfa/internal/infrastructure/repositories"
	"msa-auth-mfa/internal/infrastructure/services"
	"os"

	"go.uber.org/dig"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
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

	_ = c.Provide(func() *zap.Logger {
		// logger, err := zap.NewProduction()
		// if err != nil {
		// 	panic("No se pudo inicializar el logger: " + err.Error())
		// }
		// return logger

		cfg := zap.NewDevelopmentEncoderConfig()
		cfg.TimeKey = "time"
		cfg.EncodeTime = zapcore.ISO8601TimeEncoder // Fecha legible
		cfg.LevelKey = "level"
		cfg.EncodeLevel = zapcore.CapitalColorLevelEncoder // Colores para nivel

		cfg.MessageKey = "msg"
		cfg.CallerKey = "caller"
		cfg.StacktraceKey = "stacktrace" // habilita el campo para stacktrace

		encoder := zapcore.NewConsoleEncoder(cfg)
		core := zapcore.NewCore(encoder, zapcore.AddSync(os.Stdout), zap.DebugLevel)

		logger := zap.New(core, zap.AddStacktrace(zapcore.ErrorLevel)) // stacktrace en errores
		return logger
	})
}

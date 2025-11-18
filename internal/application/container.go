package application

import (
	"msa-auth-mfa/internal/application/usecases/auth"
	"msa-auth-mfa/internal/application/usecases/mfa"

	"go.uber.org/dig"
)

func RegisterContainer(c *dig.Container) {
	_ = c.Provide(auth.NewAuthLoginUseCase)
	_ = c.Provide(mfa.NewMfaGenerateChallengeUseCase)
	_ = c.Provide(mfa.NewMfaVerifyChallengeUseCase)
	_ = c.Provide(mfa.NewMfaAConfigurationUseCase)
	_ = c.Provide(mfa.NewMfaGetConfigurationUseCase)
	_ = c.Provide(mfa.NewMfaDeviceTrustUseCase)
}

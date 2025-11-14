package delivery

import (
	"msa-auth-mfa/internal/delivery/controllers"
	"msa-auth-mfa/internal/delivery/routes"

	"go.uber.org/dig"
)

func RegisterContainer(c *dig.Container) {

	_ = c.Provide(routes.NewHealthRouter)
	_ = c.Provide(routes.NewAuthRouter)
	_ = c.Provide(routes.NewMfaRouter)
	_ = c.Provide(routes.NewRulerRouter)

	_ = c.Provide(controllers.NewHealthController)
	_ = c.Provide(controllers.NewAuthController)
	_ = c.Provide(controllers.NewMfaController)
	_ = c.Provide(controllers.NewRulerController)

	_ = c.Provide(routes.NewRouter)
}

package routes

import (
	"msa-auth-mfa/internal/config"
	controllers "msa-auth-mfa/internal/delivery/controllers"
	grpccli "msa-auth-mfa/internal/infrastructure/grpc"

	"github.com/gin-gonic/gin"
)

type RulerRouter struct {
	Router           *gin.RouterGroup
	Config           *config.Config
	RuleEngineClient *grpccli.RuleEngineClient
}

func NewRulerRouter(router *gin.RouterGroup, baseUrl string, config *config.Config, ruleEngineClient *grpccli.RuleEngineClient) *RulerRouter {
	return &RulerRouter{
		Router:           router.Group(baseUrl),
		Config:           config,
		RuleEngineClient: ruleEngineClient,
	}
}

func (r *RulerRouter) Setup() {
	rulerController := controllers.NewRulerController(r.Config, r.RuleEngineClient)
	r.registerRoutes(rulerController)
}

func (r *RulerRouter) registerRoutes(rulerController *controllers.RulerController) {

	r.Router.GET("/health", rulerController.Health)
	r.Router.GET("/:ip/:user/:device", rulerController.EvaluateUser)
}

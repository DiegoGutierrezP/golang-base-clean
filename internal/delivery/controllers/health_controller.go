package controllers

import (
	"msa-auth-mfa/internal/config"

	"github.com/gin-gonic/gin"
)

type HealthController struct {
	Config *config.Config
}

func NewHealthController(config *config.Config) *HealthController {
	return &HealthController{
		Config: config,
	}
}

// @Summary Health
// @Description Endpoint para verificar el estado del servicio
// @Tags health
// @Produce json
// @Success 200 {object} map[string]string
// @Router /v1/health [get]
func (ctrl *HealthController) Health(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "oka",
	})
}

package controllers

import (
	"github.com/gin-gonic/gin"
)

type HealthController struct{}

func NewHealthController() *HealthController {
	return &HealthController{}
}

// @Summary Health
// @Description Endpoint para verificar el estado del servicio
// @Tags health
// @Produce json
// @Success 200 {object} map[string]string
// @Router /v1/health [get]
func (ctrl *HealthController) Health(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "Everything is good! :D",
	})
}

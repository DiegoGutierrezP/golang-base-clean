package controllers

import (
	"fmt"
	"net/http"

	grpccli "msa-auth-mfa/internal/infrastructure/grpc"

	"github.com/gin-gonic/gin"
)

type HealthController struct {
	host string
	port int
}

func NewHealthController(host string, port int) *HealthController {
	return &HealthController{host: host, port: port}
}

func (ctrl *HealthController) Check(c *gin.Context) {
	addr := fmt.Sprintf("%s:%d", ctrl.host, ctrl.port)
	name := c.DefaultQuery("name", "default")

	res, err := grpccli.CallHealth(addr, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"error":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": res.Message,
	})
}

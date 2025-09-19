package controllers

import (
	"fmt"
	grpccli "msa-auth-mfa/internal/infrastructure/grpc"

	"github.com/gin-gonic/gin"
)

type TimeController struct {
	host string
	port int
}

func NewTimeController(host string, port int) *TimeController {
	return &TimeController{host: host, port: port}
}

// GET /ms-mfa/v1/time
func (ctrl *TimeController) GetTime(c *gin.Context) {
	addr := fmt.Sprintf("%s:%d", ctrl.host, ctrl.port)

	now, err := grpccli.CallGetTime(addr)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"now": now})
}

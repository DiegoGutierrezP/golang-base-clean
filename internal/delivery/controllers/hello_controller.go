package controllers

import (
	"fmt"
	grpccli "msa-auth-mfa/internal/infrastructure/grpc"

	"github.com/gin-gonic/gin"
)

type HelloController struct {
	host string
	port int
}

func NewHelloController(host string, port int) *HelloController {
	return &HelloController{host: host, port: port}
}

func (ctrl *HelloController) GetHello(c *gin.Context) {
	name := c.Param("name")
	addr := fmt.Sprintf("%s:%d", ctrl.host, ctrl.port)

	msg, err := grpccli.CallSayHello(addr, name)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": msg})
}

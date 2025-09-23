package controllers

import (
	"fmt"
	"net/http"

	grpccli "msa-auth-mfa/internal/infrastructure/grpc"

	gin "github.com/gin-gonic/gin"
)

type RulerController struct {
	host string
	port int
}

func NewRulerController(host string, port int) *RulerController {
	return &RulerController{host: host, port: port}
}

func (ctrl *RulerController) Validate(c *gin.Context) {
	userId := c.Param("usurId")
	accion := c.Param("accion")

	params := map[string]string{}
	for key, values := range c.Request.URL.Query() {
		if len(values) > 0 {
			params[key] = values[0]
		}
	}

	addr := fmt.Sprintf("%s:%d", ctrl.host, ctrl.port)

	res, err := grpccli.CallSayRuler(addr, userId, accion, params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success":   res.IsValid,
		"message":   res.Message,
		"errorCode": res.ErrorCode,
		"data":      res.Data,
	})
}

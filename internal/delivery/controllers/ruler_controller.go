package controllers

import (
	"fmt"
	"net/http"

	grpccli "msa-auth-mfa/internal/infrastructure/grpc"

	"github.com/gin-gonic/gin"
)

type ReglaController struct {
	host string
	port int
}

func NewReglaController(host string, port int) *ReglaController {
	return &ReglaController{host: host, port: port}
}

func (ctrl *ReglaController) Validar(c *gin.Context) {
	usuarioId := c.Param("usuarioId")
	accion := c.Param("accion")

	params := map[string]string{}
	for key, values := range c.Request.URL.Query() {
		if len(values) > 0 {
			params[key] = values[0]
		}
	}

	addr := fmt.Sprintf("%s:%d", ctrl.host, ctrl.port)

	res, err := grpccli.CallSayRuler(addr, usuarioId, accion, params)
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

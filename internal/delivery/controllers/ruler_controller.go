package controllers

import (
	"fmt"
	"net/http"

	rulerpb "msa-auth-mfa/internal/domain/proto/ruler"
	grpccli "msa-auth-mfa/internal/infrastructure/grpc"

	"github.com/gin-gonic/gin"
)

type RulerController struct {
	host string
	port int
}

func NewRulerController(host string, port int) *RulerController {
	return &RulerController{host: host, port: port}
}

func (ctrl *RulerController) Ruler(c *gin.Context) {
	ip := c.Param("ip")
	user := c.Param("user")
	device := c.Param("device")

	if ip == "" || user == "" || device == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ip_address y ip_user son requeridos"})
		return
	}

	system := &rulerpb.System{
		AppName:  "MFA",
		UserId:   user,
		DeviceId: device,
	}

	payload := &rulerpb.Payload{
		Ip:             ip,
		Referer:        "prueba",
		AcceptLanguage: "prueba",
		ContentType:    "prueba",
		Origin:         "prueba",
		Host:           "prueba",
	}

	exceptions := &rulerpb.Exceptions{
		IsTrustedDevice: false,
	}

	addr := fmt.Sprintf("%s:%d", ctrl.host, ctrl.port)

	res, err := grpccli.CallEvaluateUser(addr, system, payload, exceptions)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo contactar al servicio Ruler", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"result":      res.Result,
		"message":     res.Message,
		"code":        res.Code,
		"description": res.Description,
		"timestamp":   res.Timestamp,
	})
}

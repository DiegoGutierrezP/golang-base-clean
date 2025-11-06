package controllers

import (
	"context"
	"net/http"

	"msa-auth-mfa/internal/config"
	rulerpb "msa-auth-mfa/internal/domain/proto/ruler"
	grpccli "msa-auth-mfa/internal/infrastructure/grpc"

	"github.com/gin-gonic/gin"
)

type RulerController struct {
	Config           *config.Config
	RuleEngineClient *grpccli.RuleEngineClient
}

func NewRulerController(config *config.Config, ruleEngineClient *grpccli.RuleEngineClient) *RulerController {
	return &RulerController{
		Config:           config,
		RuleEngineClient: ruleEngineClient,
	}
}

func (ctrl *RulerController) Health(c *gin.Context) {
	name := c.DefaultQuery("name", "default")

	res, err := ctrl.RuleEngineClient.CallHealth(context.TODO(), name)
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

func (ctrl *RulerController) EvaluateUser(c *gin.Context) {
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

	res, err := ctrl.RuleEngineClient.CallEvaluateUser(context.TODO(), system, payload, exceptions)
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

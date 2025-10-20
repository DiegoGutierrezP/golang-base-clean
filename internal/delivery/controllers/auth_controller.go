package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/application/usecases/auth"
	"msa-auth-mfa/pkg/utils"
)

type AuthController struct {
	authLoginUseCase *auth.AuthLoginUseCase
}

func NewAuthController(
	authLoginUseCase *auth.AuthLoginUseCase,
) *AuthController {
	return &AuthController{
		authLoginUseCase: authLoginUseCase,
	}
}

func (ctrl *AuthController) Login(c *gin.Context) {
	var loginRequest requests.AuthLoginRequest

	if err := c.ShouldBindJSON(&loginRequest); err != nil {
		c.Error(appErrors.NewBadRequestException("datos inválidos", "", err))
		return
	}

	clientDeviceInfo := utils.GetClientDeviceInfo(c)

	deviceId := c.GetHeader("x-device-id")
	loginRequest.DeviceId = deviceId

	resp, err := ctrl.authLoginUseCase.Execute(loginRequest, &clientDeviceInfo)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, responses.ApiResponse{
		Code:    resp.Code,
		Message: resp.Message,
		Data:    resp.Data,
	})
}

package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/application/usecases/auth"
	"msa-auth-mfa/internal/domain/constants/appcode"
	"msa-auth-mfa/pkg/utils"
)

const (
	DeviceCookieMaxAge = 365 * 24 * 60 * 60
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

// @Summary Iniciar sesión
// @Description Autentica al usuario y devuelve información del dispositivo y token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body requests.AuthLoginRequest true "Credenciales de inicio de sesión"
// @Success 200 {object} responses.ApiResponse{data=responses.AuthLoginResponse}
// @Router /v1/auth/login [post]
func (ctrl *AuthController) Login(c *gin.Context) {
	var request requests.AuthLoginRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(appErrors.NewRequestValidationException(err))
		return
	}

	clientDeviceInfo := utils.GetClientDeviceInfo(c)
	request.DeviceId = utils.GetDeviceId(c)

	// deviceId is required when device type is mobile
	if utils.IsMobileDevice(clientDeviceInfo.UserAgent) {
		if request.DeviceId == "" {
			c.Error(appErrors.NewBadRequestException(
				"El identificador del dispositivo es requerido",
				appcode.MfaDeviceIdRequired,
				nil,
			))
			return
		}

		// append deviceId as part of device information
		clientDeviceInfo.ID = request.DeviceId
	}

	resp, err := ctrl.authLoginUseCase.Execute(request, &clientDeviceInfo)
	if err != nil {
		c.Error(err)
		return
	}

	if resp.Data.DeviceId != "" {
		c.SetCookie("x-device-id", resp.Data.DeviceId, DeviceCookieMaxAge, "/", "", true, true)
	}

	c.JSON(http.StatusOK, responses.ApiResponse{
		Code:    resp.Code,
		Message: resp.Message,
		Data:    resp.Data,
	})
}

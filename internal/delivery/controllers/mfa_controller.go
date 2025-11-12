package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/application/usecases/mfa"
	"msa-auth-mfa/internal/domain/constants/appcode"
	"msa-auth-mfa/pkg/utils"
)

type MfaController struct {
	mfaGenerateChallengeUseCase *mfa.MfaGenerateChallengeUseCase
	mfaVerifyChallengeUseCase   *mfa.MfaVerifyChallengeUseCase
	mfaConfigurationUseCase     *mfa.MfaAConfigurationUseCase
	mfaDeviceTrustUseCase       *mfa.MfaDeviceTrustUseCase
}

func NewMfaController(
	mfaGenerateChallengeUseCase *mfa.MfaGenerateChallengeUseCase,
	mfaVerifyChallengeUseCase *mfa.MfaVerifyChallengeUseCase,
	mfaConfigurationUseCase *mfa.MfaAConfigurationUseCase,
	mfaDeviceTrustUseCase *mfa.MfaDeviceTrustUseCase,
) *MfaController {
	return &MfaController{
		mfaGenerateChallengeUseCase: mfaGenerateChallengeUseCase,
		mfaVerifyChallengeUseCase:   mfaVerifyChallengeUseCase,
		mfaConfigurationUseCase:     mfaConfigurationUseCase,
		mfaDeviceTrustUseCase:       mfaDeviceTrustUseCase,
	}
}

func (ctrl *MfaController) MfaGenerateChallenge(c *gin.Context) {

	var request requests.MfaGenerateChallengeRequest
	if err := c.ShouldBind(&request); err != nil {
		c.Error(appErrors.NewRequestValidationException(err))
		return
	}

	request.AccessToken = utils.GetBearerToken(c)
	request.DeviceId = utils.GetDeviceId(c) // optional

	resp, err := ctrl.mfaGenerateChallengeUseCase.Execute(request)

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

func (ctrl *MfaController) MfaVerifyChallenge(c *gin.Context) {
	var request requests.MfaVerifyChallengeRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(appErrors.NewRequestValidationException(err))
		return
	}

	clientDeviceInfo := utils.GetClientDeviceInfo(c)
	request.DeviceId = utils.GetDeviceId(c)

	if utils.IsMobileDevice(clientDeviceInfo.UserAgent) {
		if request.DeviceId == "" {
			c.Error(appErrors.NewBadRequestException(
				"El identificar del dispositivo es requerido",
				"",
				nil,
			))
			return
		}

		// append deviceId as part of device information
		clientDeviceInfo.ID = request.DeviceId
	}

	resp, err := ctrl.mfaVerifyChallengeUseCase.Execute(request, &clientDeviceInfo)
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

func (ctrl *MfaController) MfaConfiguration(c *gin.Context) {
	var request requests.MfaConfigurationRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(appErrors.NewRequestValidationException(err))
		return
	}

	userPayload, exists := c.Get("user")
	if !exists {
		c.Error(appErrors.NewUnauthorizedException("Usuario no autenticado", "", nil))
		return
	}

	user := userPayload.(*dtos.AuthAccessTokenPayload)

	err := ctrl.mfaConfigurationUseCase.Execute(&request, user.UserId)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, responses.ApiResponse{
		Code:    appcode.MfaConfigSucess,
		Message: "MFA configurado correctamente",
	})
}

func (ctrl *MfaController) MfaValidateAuthorization(c *gin.Context) {
	payload, exists := c.Get("mfaAuth")
	if !exists {
		c.Error(appErrors.NewUnauthorizedException("Usuario no autenticado", "", nil))
		return
	}

	data := payload.(*dtos.MfaTokenPayload)

	c.JSON(http.StatusOK, responses.ApiResponse{
		Code: "",
		Data: data,
	})
}

func (ctrl *MfaController) MfaDevicesTrust(c *gin.Context) {
	var request requests.MfaDeviceTrustRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(appErrors.NewRequestValidationException(err))
		return
	}

	userPayload, exists := c.Get("user")
	if !exists {
		c.Error(appErrors.NewUnauthorizedException("Usuario no autenticado", "", nil))
		return
	}

	user := userPayload.(*dtos.AuthAccessTokenPayload)

	err := ctrl.mfaDeviceTrustUseCase.Execute(&request, user.UserId)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, responses.ApiResponse{
		Message: "MFA dispositivo actualizado correctamente",
	})
}

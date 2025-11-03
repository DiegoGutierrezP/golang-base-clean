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
	mfaGenerateChallengeUseCase     *mfa.MfaGenerateChallengeUseCase
	mfaVerifyChallengeUseCase       *mfa.MfaVerifyChallengeUseCase
	mfaValidateAuthorizationUseCase *mfa.MfaValidateAuthorizationUseCase
	mfaConfigurationUseCase         *mfa.MfaAConfigurationUseCase
	mfaDeviceTrustUseCase           *mfa.MfaDeviceTrustUseCase
}

func NewMfaController(
	mfaGenerateChallengeUseCase *mfa.MfaGenerateChallengeUseCase,
	mfaVerifyChallengeUseCase *mfa.MfaVerifyChallengeUseCase,
	mfaValidateAuthorizationUseCase *mfa.MfaValidateAuthorizationUseCase,
	mfaConfigurationUseCase *mfa.MfaAConfigurationUseCase,
	mfaDeviceTrustUseCase *mfa.MfaDeviceTrustUseCase,
) *MfaController {
	return &MfaController{
		mfaGenerateChallengeUseCase:     mfaGenerateChallengeUseCase,
		mfaVerifyChallengeUseCase:       mfaVerifyChallengeUseCase,
		mfaValidateAuthorizationUseCase: mfaValidateAuthorizationUseCase,
		mfaConfigurationUseCase:         mfaConfigurationUseCase,
		mfaDeviceTrustUseCase:           mfaDeviceTrustUseCase,
	}
}

func (ctrl *MfaController) MfaGenerateChallenge(c *gin.Context) {

	var request requests.MfaGenerateChallengeRequest
	if err := c.ShouldBind(&request); err != nil {
		c.Error(appErrors.NewRequestValidationException(err))
		return
	}

	request.AccessToken = utils.GetBearerToken(c)
	request.DeviceId = c.GetHeader("x-device-id")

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
	request.DeviceId = c.GetHeader("x-device-id")

	resp, err := ctrl.mfaVerifyChallengeUseCase.Execute(request, &clientDeviceInfo)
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
	mfaAuthorizationToken := c.GetHeader("x-mfa-authorization")

	if mfaAuthorizationToken == "" {
		c.Error(appErrors.NewUnauthorizedException("MFA Authorization token es requerido", "", nil))
		return
	}

	resp, err := ctrl.mfaValidateAuthorizationUseCase.Execute(mfaAuthorizationToken)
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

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
	mfaGetConfigurationUseCase  *mfa.MfaGetConfigurationUseCase
	mfaDeviceTrustUseCase       *mfa.MfaDeviceTrustUseCase
}

func NewMfaController(
	mfaGenerateChallengeUseCase *mfa.MfaGenerateChallengeUseCase,
	mfaVerifyChallengeUseCase *mfa.MfaVerifyChallengeUseCase,
	mfaConfigurationUseCase *mfa.MfaAConfigurationUseCase,
	mfaGetConfigurationUseCase *mfa.MfaGetConfigurationUseCase,
	mfaDeviceTrustUseCase *mfa.MfaDeviceTrustUseCase,
) *MfaController {
	return &MfaController{
		mfaGenerateChallengeUseCase: mfaGenerateChallengeUseCase,
		mfaVerifyChallengeUseCase:   mfaVerifyChallengeUseCase,
		mfaConfigurationUseCase:     mfaConfigurationUseCase,
		mfaGetConfigurationUseCase:  mfaGetConfigurationUseCase,
		mfaDeviceTrustUseCase:       mfaDeviceTrustUseCase,
	}
}

// @Summary Generar desafío MFA
// @Description Genera un desafío OTP para autenticación multifactor. Requiere token de acceso válido.
// @Tags mfa
// @Accept json
// @Produce json
// @Param request body requests.MfaGenerateChallengeRequest true "Datos para generar el desafío"
// @Success 200 {object} responses.ApiResponse{data=responses.MfaChallengeResponse} "Desafío generado exitosamente"
// @Router /v1/mfa/challenge [post]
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
		Code: appcode.MfaChallengeCreated,
		Data: resp,
	})
}

// @Summary Verficar desafío MFA
// @Description Verifica un desafío OTP para autenticación multifactor.
// @Tags mfa
// @Accept json
// @Produce json
// @Param request body requests.MfaVerifyChallengeRequest true "Datos para generar el desafío"
// @Success 200 {object} responses.ApiResponse{data=responses.MfaVerifyResponse} "Desafío verificado exitosamente"
// @Router /v1/mfa/challenge/verify [post]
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
				appcode.MfaDeviceIdRequired,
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

// @Summary Configurar MFA
// @Description Configura el método de autenticación multifactor para el usuario autenticado.
// @Tags mfa
// @Accept json
// @Produce json
// @Param request body requests.MfaConfigurationRequest true "Datos para configurar MFA"
// @Success 200 {object} responses.ApiResponse "MFA configurado correctamente"
// @Security BearerAuth
// @Router /v1/mfa/configuration [patch]
func (ctrl *MfaController) MfaConfiguration(c *gin.Context) {
	var request requests.MfaConfigurationRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(appErrors.NewRequestValidationException(err))
		return
	}

	userPayload, exists := c.Get("user")
	if !exists {
		c.Error(appErrors.NewUnauthorizedException("Usuario no autenticado", appcode.AuthUserNotAuthenticated, nil))
		return
	}

	user := userPayload.(*dtos.AuthAccessTokenPayload)

	resp, err := ctrl.mfaConfigurationUseCase.Execute(&request, user.UserId)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, responses.ApiResponse{
		Code:    appcode.MfaConfigSucess,
		Data:    resp,
		Message: "MFA configurado correctamente",
	})
}

// @Summary Obtener configuracion MFA
// @Description Obtiene la configuracion MFA para el usuario autenticado
// @Tags mfa
// @Accept json
// @Produce json
// @Success 200 {object} responses.ApiResponse
// @Security BearerAuth
// @Router /v1/mfa/configuration [get]
func (ctrl *MfaController) MfaGetConfiguration(c *gin.Context) {
	userPayload, exists := c.Get("user")
	if !exists {
		c.Error(appErrors.NewUnauthorizedException("Usuario no autenticado", appcode.AuthUserNotAuthenticated, nil))
		return
	}

	user := userPayload.(*dtos.AuthAccessTokenPayload)

	resp, err := ctrl.mfaGetConfigurationUseCase.Execute(user.UserId)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, responses.ApiResponse{
		Data: resp,
	})
}

// @Summary Confiar en dispositivo
// @Description Marca un dispositivo como confiable para reducir desafíos MFA en futuras autenticaciones.
// @Tags mfa
// @Accept json
// @Produce json
// @Param request body requests.MfaDeviceTrustRequest true "Datos del dispositivo a confiar"
// @Success 200 {object} responses.ApiResponse "Dispositivo marcado como confiable"
// @Security BearerAuth
// @Router /v1/mfa/devices/trusted [patch]
func (ctrl *MfaController) MfaDevicesTrust(c *gin.Context) {
	var request requests.MfaDeviceTrustRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(appErrors.NewRequestValidationException(err))
		return
	}

	userPayload, exists := c.Get("user")
	if !exists {
		c.Error(appErrors.NewUnauthorizedException("Usuario no autenticado", appcode.AuthUserNotAuthenticated, nil))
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

// @Summary Validar autorización MFA
// @Description Valida el token MFA generado previamente para completar acciones criticas del sistema
// @Tags mfa
// @Produce json
// @Success 200 {object} responses.ApiResponse "Autorización MFA validada"
// @Router /v1/mfa/validate-authorization [post]
func (ctrl *MfaController) MfaValidateAuthorization(c *gin.Context) {
	payload, exists := c.Get("mfaAuth")
	if !exists {
		c.Error(appErrors.NewUnauthorizedException("Usuario no autenticado", appcode.AuthUserNotAuthenticated, nil))
		return
	}

	data := payload.(*dtos.MfaTokenPayload)

	c.JSON(http.StatusOK, responses.ApiResponse{
		Code: "",
		Data: data,
	})
}

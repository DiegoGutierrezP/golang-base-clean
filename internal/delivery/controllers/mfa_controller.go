package controllers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/application/usecases/mfa"
	"msa-auth-mfa/pkg/utils"
)

type MfaController struct {
	mfaGenerateChallengeUseCase     *mfa.MfaGenerateChallengeUseCase
	mfaVerifyChallengeUseCase       *mfa.MfaVerifyChallengeUseCase
	mfaValidateAuthorizationUseCase *mfa.MfaValidateAuthorizationUseCase
	mfaActivatedUseCase             *mfa.MfaActivatedUseCase
}

func NewMfaController(
	mfaGenerateChallengeUseCase *mfa.MfaGenerateChallengeUseCase,
	mfaVerifyChallengeUseCase *mfa.MfaVerifyChallengeUseCase,
	mfaValidateAuthorizationUseCase *mfa.MfaValidateAuthorizationUseCase,
	mfaActivatedUseCase *mfa.MfaActivatedUseCase,
) *MfaController {
	return &MfaController{
		mfaGenerateChallengeUseCase:     mfaGenerateChallengeUseCase,
		mfaVerifyChallengeUseCase:       mfaVerifyChallengeUseCase,
		mfaValidateAuthorizationUseCase: mfaValidateAuthorizationUseCase,
		mfaActivatedUseCase:             mfaActivatedUseCase,
	}
}

func (ctrl *MfaController) MfaGenerateChallenge(c *gin.Context) {

	var request requests.MfaGenerateChallengeRequest
	if err := c.ShouldBind(&request); err != nil {
		c.Error(appErrors.NewBadRequestException("Datos inválidos", "", err))
		return
	}

	request.AccessToken = utils.GetBearerToken(c)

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
		c.Error(appErrors.NewBadRequestException("Datos inválidos", "", err))
		return
	}

	clientDeviceInfo := utils.GetClientDeviceInfo(c)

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

func (ctrl *MfaController) MfaActivated(c *gin.Context) {
	var request requests.MfaActivatedRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(appErrors.NewBadRequestException("Datos invalidos", "", err))
		return
	}

	calimacoSession := c.GetHeader("calimaco-session")

	var resp bool
	var err error

	resp, err = ctrl.mfaActivatedUseCase.Execute(&request, calimacoSession)
	fmt.Println(`Exceute REs`, resp)
	fmt.Println(`Error: `, err)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, responses.ApiResponse{
		Code:    "ACTIVATED_MFA_OK",
		Message: "Se realizo la activacion correctamente",
	})
}

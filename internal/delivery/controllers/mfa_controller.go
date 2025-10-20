package controllers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/application/usecases/mfa"
)

type MfaController struct {
	mfaChallengeUseCase             *mfa.MfaChallengeUseCase
	mfaVerifyUseCase                *mfa.MfaVerifyUseCase
	mfaValidateAuthorizationUseCase *mfa.MfaValidateAuthorizationUseCase
	mfaActivatedUseCase             *mfa.MfaActivatedUseCase
}

func NewMfaController(
	mfaChallengeUseCase *mfa.MfaChallengeUseCase,
	mfaVerifyUseCase *mfa.MfaVerifyUseCase,
	mfaValidateAuthorizationUseCase *mfa.MfaValidateAuthorizationUseCase,
	mfaActivatedUseCase *mfa.MfaActivatedUseCase,
) *MfaController {
	return &MfaController{
		mfaChallengeUseCase:             mfaChallengeUseCase,
		mfaVerifyUseCase:                mfaVerifyUseCase,
		mfaValidateAuthorizationUseCase: mfaValidateAuthorizationUseCase,
		mfaActivatedUseCase:             mfaActivatedUseCase,
	}
}

func (ctrl *MfaController) MfaChallenge(c *gin.Context) {

	var request requests.MfaChallengeRequest
	if err := c.ShouldBind(&request); err != nil {
		c.Error(appErrors.NewBadRequestException("Datos inválidos", "", err))
		return
	}

	tokenString := c.GetHeader("Authorization")

	if len(tokenString) > 7 {
		tokenString = tokenString[7:] // Remove "Bearer " prefix
	}

	resp, err := ctrl.mfaChallengeUseCase.Execute(request, nil, &tokenString)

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

func (ctrl *MfaController) MfaVerify(c *gin.Context) {
	var request requests.MfaVerifyRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(appErrors.NewBadRequestException("Datos inválidos", "", err))
		return
	}

	resp, err := ctrl.mfaVerifyUseCase.Execute(&request)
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

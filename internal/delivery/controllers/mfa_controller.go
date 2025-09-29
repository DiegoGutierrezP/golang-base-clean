package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/application/usecases/mfa"
)

type MfaController struct {
	mfaChallengeUseCase          *mfa.MfaChallengeUseCase
	mfaChallengeBySessionUseCase *mfa.MfaChallengeBySessionUseCase
	mfaVerifyUseCase             *mfa.MfaVerifyUseCase
}

func NewMfaController(
	mfaChallengeUseCase *mfa.MfaChallengeUseCase,
	mfaChallengeBySessionUseCase *mfa.MfaChallengeBySessionUseCase,
	mfaVerifyUseCase *mfa.MfaVerifyUseCase,
) *MfaController {
	return &MfaController{
		mfaChallengeUseCase:          mfaChallengeUseCase,
		mfaChallengeBySessionUseCase: mfaChallengeBySessionUseCase,
		mfaVerifyUseCase:             mfaVerifyUseCase,
	}
}

func (ctrl *MfaController) MfaChallenge(c *gin.Context) {

	var request requests.MfaChallengeRequest
	if err := c.ShouldBind(&request); err != nil {
		c.Error(appErrors.NewBadRequestException("Datos inválidos", "", err))
		return
	}

	calimacoSession := c.GetHeader("calimaco-session")

	var resp *responses.UseCaseBaseResponse[dtos.MfaChallengeDto]
	var err error
	if request.ChallengeId != "" {
		resp, err = ctrl.mfaChallengeUseCase.Execute(&request)
	} else if calimacoSession != "" {
		resp, err = ctrl.mfaChallengeBySessionUseCase.Execute(&requests.MfaChallengeSessionRequest{CalimacoSession: calimacoSession})
	} else {
		c.Error(appErrors.NewBadRequestException("Parametros no proporcionados", "", nil))
		return
	}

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

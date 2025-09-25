package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/requests"
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/application/usecases/auth"
)

type AuthController struct {
	authLoginUseCase    *auth.AuthLoginUseCase
	mfaChallengeUseCase *auth.MfaChallengeUseCase
	mfaVerifyUseCase    *auth.MfaVerifyUseCase
}

func NewAuthController(
	authLoginUseCase *auth.AuthLoginUseCase,
	mfaChallengeUseCase *auth.MfaChallengeUseCase,
	mfaVerifyUseCase *auth.MfaVerifyUseCase,
) *AuthController {
	return &AuthController{
		authLoginUseCase:    authLoginUseCase,
		mfaChallengeUseCase: mfaChallengeUseCase,
		mfaVerifyUseCase:    mfaVerifyUseCase,
	}
}

func (ctrl *AuthController) Login(c *gin.Context) {
	var loginRequest requests.AuthLoginRequest

	if err := c.ShouldBindJSON(&loginRequest); err != nil {
		c.Error(appErrors.NewBadRequestException("datos inválidos", "", err))
		return
	}

	resp, err := ctrl.authLoginUseCase.Execute(&loginRequest)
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

func (ctrl *AuthController) MfaChallenge(c *gin.Context) {
	var request requests.AuthMfaChallengeRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(appErrors.NewBadRequestException("datos inválidos", "", err))
		return
	}

	resp, err := ctrl.mfaChallengeUseCase.Execute(&request)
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

func (ctrl *AuthController) MfaVerify(c *gin.Context) {
	var request requests.AuthMfaVerifyRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(err)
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

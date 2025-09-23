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
	authLoginUseCase   *auth.AuthLoginUseCase
	verifyLoginUseCase *auth.VerifyLoginUseCase
}

func NewAuthController(
	authLoginUseCase *auth.AuthLoginUseCase,
	verifyLoginUseCase *auth.VerifyLoginUseCase,
) *AuthController {
	return &AuthController{
		authLoginUseCase:   authLoginUseCase,
		verifyLoginUseCase: verifyLoginUseCase,
	}
}

func (ctrl *AuthController) Login(c *gin.Context) {
	var loginRequest requests.AuthLoginRequest

	if err := c.ShouldBindJSON(&loginRequest); err != nil {
		c.Error(appErrors.NewBadRequestException("datos inválidos", err.Error()))
		return
	}

	resp, err := ctrl.authLoginUseCase.Execute(&loginRequest)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, responses.ApiResponse{
		Message: "login correcto",
		Data:    resp,
	})
}

func (ctrl *AuthController) VerifyLogin(c *gin.Context) {
	var request requests.AuthVerifyLoginRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(appErrors.NewBadRequestException("datos inválidos", err.Error()))
		return
	}

	resp, err := ctrl.verifyLoginUseCase.Execute(&request)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, responses.ApiResponse{
		Message: "oka",
		Data:    resp,
	})
}

package middleware

import (
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/infrastructure/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func MfaAuthMiddleware(tokenService *services.TokenSignerService) gin.HandlerFunc {
	return func(c *gin.Context) {

		mfaAuthorizationToken := c.GetHeader("x-mfa-authorization")

		if mfaAuthorizationToken == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, responses.ApiResponse{
				Message: "No autorizado",
			})
			return
		}

		payload, err := tokenService.ValidateMfaToken(mfaAuthorizationToken)

		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, responses.ApiResponse{
				Message: "No autorizado, token no válido",
			})
			return
		}

		c.Set("mfaAuth", payload)
		c.Next()
	}
}

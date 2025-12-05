package middleware

import (
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/domain/constants/appcode"
	"msa-auth-mfa/internal/infrastructure/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(tokenService *services.TokenSignerService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")

		if tokenString == "" || len(tokenString) < 7 || tokenString[:7] != "Bearer " {
			c.AbortWithStatusJSON(http.StatusUnauthorized, responses.ApiResponse{
				Code:    appcode.NotAuthorized,
				Message: "No autorizado",
			})
			return
		}

		tokenString = tokenString[7:] // Remove "Bearer " prefix

		payload, err := tokenService.ValidateAccessToken(tokenString)

		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, responses.ApiResponse{
				Code:    appcode.NotAuthorizedInvalidToken,
				Message: "No autorizado, token no válido",
			})
			return
		}

		c.Set("user", payload)
		c.Next()
	}
}

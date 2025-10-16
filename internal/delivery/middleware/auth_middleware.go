package middleware

import (
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/infrastructure/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(tokenService *services.TokenSignerService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")

		if tokenString == "" || len(tokenString) < 7 || tokenString[:7] != "Bearer " {
			c.AbortWithStatusJSON(http.StatusUnauthorized, responses.ApiResponse{
				Message: "Encabezado de autorización faltante o no válido",
			})
			return
		}

		tokenString = tokenString[7:] // Remove "Bearer " prefix

		payload, err := tokenService.ValidateAccessToken(tokenString)

		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, responses.ApiResponse{
				Message: "Token inválido",
			})
			return
		}

		c.Set("user", payload)
		c.Next()
	}
}

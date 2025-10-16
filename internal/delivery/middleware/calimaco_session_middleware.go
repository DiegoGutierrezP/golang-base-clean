package middleware

import (
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/infrastructure/gateways"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CalimacoSessionMiddleware(calimacoGateway *gateways.CalimacoGateway) gin.HandlerFunc {
	return func(c *gin.Context) {
		calimacoSession := c.GetHeader("calimaco-session")

		if calimacoSession == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, responses.ApiResponse{
				Message: "Calimaco session faltante o no válido",
			})
			return
		}

		calimacoResponse, err := calimacoGateway.ValidateSession(calimacoSession)

		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, responses.ApiResponse{
				Message: "Ocurrio un error con la api calimaco",
			})
			return
		}

		if !calimacoResponse.IsSuccess() {
			c.AbortWithStatusJSON(http.StatusUnauthorized, responses.ApiResponse{
				Message: "Calimaco session inválido",
			})
			return
		}

		calimacoUser := calimacoResponse.User

		c.Set("calimacoUser", calimacoUser)
		c.Next()
	}
}

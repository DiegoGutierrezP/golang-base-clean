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
				Message: "Calimaco session es requerido",
			})
			return
		}

		calimacoResponse, err := calimacoGateway.ValidateSession(calimacoSession)

		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, responses.ApiResponse{
				Message: "Ocurrio un error al validar la session de calimaco",
			})
			return
		}

		if !calimacoResponse.IsSuccess() {
			c.AbortWithStatusJSON(http.StatusUnauthorized, responses.ApiResponse{
				Message: "Calimaco session no válido",
			})
			return
		}

		calimacoUser := calimacoResponse.User

		c.Set("calimacoUser", calimacoUser)
		c.Next()
	}
}

package middleware

import (
	"net/http"

	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/responses"

	"github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err

			// Si es AppError, responde con el StatusCode correcto
			if appErr, ok := err.(*appErrors.AppError); ok {
				c.JSON(appErr.StatusCode, responses.ApiResponse{
					Message: appErr.Message,
					Error:   appErr.Detail, // ⚠️ en prod puedes omitir esto
				})
				c.Abort()
				return
			}

			// Si es error genérico, responde 500
			c.JSON(http.StatusInternalServerError, responses.ApiResponse{
				Message: "internal server error",
				Error:   err.Error(),
			})
			c.Abort()
		}
	}
}

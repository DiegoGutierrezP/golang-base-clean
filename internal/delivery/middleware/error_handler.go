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

			// 1. Errores de validación (binding/validator)
			// var ve validator.ValidationErrors
			// if errors.As(err, &ve) {
			// 	out := make(map[string]string, len(ve))
			// 	for _, fe := range ve {
			// 		out[fe.Field()] = fe.Value()
			// 	}
			// 	c.JSON(http.StatusBadRequest, gin.H{"errors": out})
			// 	c.Abort()
			// 	return
			// }

			// Si es AppError, responde con el StatusCode correcto

			if appErr, ok := err.(*appErrors.AppError); ok {

				errDetail := ""
				if appErr.OriginError != nil {
					errDetail = appErr.OriginError.Error()
				}

				c.JSON(appErr.StatusCode, responses.ApiResponse{
					Code:         appErr.AppCode,
					Message:      appErr.Message,
					ErrorDetails: errDetail,
				})
				c.Abort()
				return
			}

			// Si es error genérico, responde 500
			c.JSON(http.StatusInternalServerError, responses.ApiResponse{
				Message:      "internal server error",
				ErrorDetails: err.Error(),
			})
			c.Abort()
		}
	}
}

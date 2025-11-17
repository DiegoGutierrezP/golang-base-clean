package middleware

import (
	"net/http"

	appErrors "msa-auth-mfa/internal/application/errors"
	"msa-auth-mfa/internal/application/models/responses"
	"msa-auth-mfa/internal/application/validations"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func ErrorHandler(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err

			if appErr, ok := err.(*appErrors.AppError); ok {

				errDetail := ""
				if appErr.OriginError != nil {
					// errDetail = appErr.OriginError.Error()
					errDetail = validations.ParseValidationErrors(appErr.OriginError)
				}

				c.JSON(appErr.StatusCode, responses.ApiResponse{
					Code:         appErr.AppCode,
					Message:      appErr.Message,
					Data:         appErr.Data,
					ErrorDetails: errDetail,
				})
				c.Abort()
				return
			}

			logger.Error("internal server error", zap.Error(err))
			// Si es error genérico, responde 500
			c.JSON(http.StatusInternalServerError, responses.ApiResponse{
				Message:      "internal server error",
				ErrorDetails: err.Error(),
			})
			c.Abort()
		}
	}
}

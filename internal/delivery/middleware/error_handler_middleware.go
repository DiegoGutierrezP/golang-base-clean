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

			statusCode := http.StatusInternalServerError
			apiErrorResponse := responses.ApiResponse{
				Message:      "internal server error",
				ErrorDetails: err.Error(),
			}

			if appErr, ok := err.(*appErrors.AppError); ok {

				errDetail := ""
				if appErr.OriginError != nil {
					// errDetail = appErr.OriginError.Error()
					errDetail = validations.ParseValidationErrors(appErr.OriginError)
				}

				statusCode = appErr.StatusCode
				apiErrorResponse.Code = appErr.AppCode
				apiErrorResponse.Message = appErr.Message
				apiErrorResponse.ErrorDetails = errDetail
			}

			// logger.Error("Error handler",
			// 	zap.Int("statusCode", statusCode),
			// 	zap.String("appCode", string(apiErrorResponse.Code)),
			// 	zap.String("message", apiErrorResponse.Message),
			// 	zap.String("errorDetail", apiErrorResponse.ErrorDetails))

			// Si es error genérico, responde 500
			c.JSON(statusCode, apiErrorResponse)
			c.Abort()
		}
	}
}

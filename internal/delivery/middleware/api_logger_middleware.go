package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"msa-auth-mfa/internal/application/models/dtos"
	"msa-auth-mfa/internal/domain/entities"
	"msa-auth-mfa/pkg/utils"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type responseWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	rw.body.Write(b)
	return rw.ResponseWriter.Write(b)
}

func ApiLogger(logger *zap.Logger, db *gorm.DB) gin.HandlerFunc {
	skipPaths := []string{
		"/v1/health",
		"/swagger", // UI general
		"/swagger/index.html",
		"/swagger/doc.json"}

	return func(c *gin.Context) {

		// Ignorar some paths
		for _, path := range skipPaths {
			if strings.Contains(c.Request.URL.Path, path) {
				c.Next()
				return
			}
		}

		// Leer body del request
		bodyBytes, _ := io.ReadAll(c.Request.Body)
		c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		// Capturar response (interceptor)
		rw := &responseWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = rw

		ip := utils.GetClientIP(c)

		c.Next()

		bodyRequest := sanitizeBody(bodyBytes)
		bodyResponseBytes := rw.body.Bytes()

		var userId *int64
		userPayload, exists := c.Get("user")
		if exists {
			user := userPayload.(*dtos.AuthAccessTokenPayload)
			userId = &user.UserId
		}

		bodyResponse := sanitizeBody(bodyResponseBytes)

		// Log zap
		logger.Info("API Log",
			zap.String("ip", ip),
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.String("authorization", c.Request.Header.Get("Authorization")),
			zap.ByteString("request", bodyRequest),
			zap.ByteString("response", bodyResponse),
			zap.Int64p("userId", userId),
			zap.Int("status", rw.Status()),
		)

		// Guardar en DB
		logEntity := entities.ApiLog{
			IpAddress: ip,
			Method:    c.Request.Method,
			Path:      c.Request.URL.Path,
			Request:   string(bodyRequest),
			Response:  string(bodyResponse),
			UserId:    userId,
			Status:    rw.Status(),
		}

		go func(log entities.ApiLog) {
			if err := db.Create(&log).Error; err != nil {
				logger.Error("failed to save API log", zap.Error(err))
			}
		}(logEntity)

	}
}

func sanitizeBody(bodyBytes []byte) []byte {
	var requestMap map[string]any
	sanitizedBody := bodyBytes
	if err := json.Unmarshal(bodyBytes, &requestMap); err == nil {
		sensitiveFields := []string{"password", "data"} // add specific filed is need
		for _, field := range sensitiveFields {
			delete(requestMap, field)
		}
		sanitizedBody, _ = json.Marshal(requestMap)
	}
	return sanitizedBody
}

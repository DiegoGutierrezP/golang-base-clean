package utils

import (
	"msa-auth-mfa/pkg/dtos"
	"strings"

	"github.com/gin-gonic/gin"
)

func GetClientIP(c *gin.Context) string {
	headersToCheck := []string{
		"cf-connecting-ip", // Cloudflare
		"x-forwarded-for",  // Proxies
		"clientip",         // Custom header
		"x-real-ip",        // Nginx / Load balancer
	}

	for _, header := range headersToCheck {
		value := c.GetHeader(header)
		if value != "" {
			// Puede contener múltiples IPs separadas por coma
			parts := strings.Split(value, ",")
			return strings.TrimSpace(parts[0])
		}
	}

	// Si no se encontró en cabeceras, usar la IP detectada por Gin
	return c.ClientIP()
}

func GetClientDeviceInfo(c *gin.Context) dtos.ClientDeviceInfo {
	return dtos.ClientDeviceInfo{
		IP:             GetClientIP(c),
		UserAgent:      c.GetHeader("User-Agent"),
		Referer:        c.GetHeader("Referer"),
		AcceptLanguage: c.GetHeader("Accept-Language"),
		ContentType:    c.GetHeader("Content-Type"),
		Origin:         c.GetHeader("Origin"),
		Host:           c.GetHeader("Host"),
	}
}

func GetBearerToken(c *gin.Context) string {
	authHeader := c.GetHeader("Authorization")

	if strings.HasPrefix(authHeader, "Bearer ") {
		return strings.TrimSpace(authHeader[7:])
	}

	return ""
}

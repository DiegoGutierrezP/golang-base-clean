package utils

import (
	"fmt"
	"msa-auth-mfa/pkg/dtos"
	"strings"

	"github.com/gin-gonic/gin"
)

func GetClientIP(c *gin.Context) string {
	headersToCheck := []string{
		"clientip",         // Custom header
		"cf-connecting-ip", // Cloudflare
		"x-forwarded-for",  // Proxies
		"x-real-ip",        // Nginx / Load balancer
	}

	for _, header := range headersToCheck {
		value := c.GetHeader(header)
		if value != "" {
			fmt.Printf("Header %s: %s\n", header, value)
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

func GetDeviceId(c *gin.Context) string {
	// 1.Try to read from cookies
	deviceIdCookie, _ := c.Cookie("x-device-id")

	// 2. Try to read from headers (mobiles)
	deviceIdHeader := c.GetHeader("x-device-id")

	// 3. Priority: cookie > header > body
	switch {
	case deviceIdCookie != "":
		return deviceIdCookie
	case deviceIdHeader != "":
		return deviceIdHeader
	default:
		return ""
	}
}

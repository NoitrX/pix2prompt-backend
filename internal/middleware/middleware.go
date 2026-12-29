package middleware

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"pix2prompt-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

func CORSMiddleware(allowedOrigins []string) gin.HandlerFunc {
	originSet := make(map[string]bool, len(allowedOrigins))
	for _, o := range allowedOrigins {
		originSet[o] = true
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" && (originSet["*"] || originSet[origin]) {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
		} else if len(allowedOrigins) > 0 && origin == "" {
			c.Header("Access-Control-Allow-Origin", allowedOrigins[0])
		}
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-Admin-Key")
		c.Header("Access-Control-Max-Age", "86400")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func IsValidAdminRequest(c *gin.Context, expectedKey string) bool {
	if expectedKey == "" {
		return false
	}
	candidate := strings.TrimSpace(c.GetHeader("X-Admin-Key"))
	if candidate == "" {
		auth := strings.TrimSpace(c.GetHeader("Authorization"))
		if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
			candidate = strings.TrimSpace(auth[7:])
		}
	}
	if len(candidate) != len(expectedKey) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(candidate), []byte(expectedKey)) == 1
}

func RequireAdmin(expectedKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !IsValidAdminRequest(c, expectedKey) {
			utils.RespondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Valid X-Admin-Key passcode is required for content curation.")
			c.Abort()
			return
		}
		c.Next()
	}
}

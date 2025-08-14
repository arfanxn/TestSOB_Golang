package middlewares

import (
	"crypto/x509"
	"encoding/pem"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type JWTMiddleware struct {
	PublicKeyPEM string
	Issuer       string
	Audience     string
}

func (m *JWTMiddleware) parseKey() (any, error) {
	block, _ := pem.Decode([]byte(m.PublicKeyPEM))
	if block == nil {
		return nil, jwt.ErrTokenMalformed
	}
	return x509.ParsePKIXPublicKey(block.Bytes)
}

func (m *JWTMiddleware) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		hdr := c.GetHeader("Authorization")
		if !strings.HasPrefix(hdr, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}
		tokenStr := strings.TrimPrefix(hdr, "Bearer ")
		key, err := m.parseKey()
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid key"})
			return
		}
		parsed, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) { return key, nil },
			jwt.WithIssuer(m.Issuer), jwt.WithAudience(m.Audience))
		if err != nil || !parsed.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		c.Set("claims", parsed.Claims)
		c.Next()
	}
}

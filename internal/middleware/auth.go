package middleware

import (
	nethttp "net/http"
	"strings"

	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
	serviceports "test-backend-1-kevlon-pixel/internal/core/ports/services"
	"test-backend-1-kevlon-pixel/internal/dto"

	"github.com/gin-gonic/gin"
)

const claimsContextKey = "auth_claims"

func RequireAuth(authService serviceports.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := extractBearerToken(c.GetHeader("Authorization"))
		if !ok {
			c.AbortWithStatusJSON(nethttp.StatusUnauthorized, dto.NewErrorResponse(string(domainerrors.ErrorCodeUnauthorized), "missing or invalid authorization header"))
			return
		}

		claims, err := authService.ParseToken(token)
		if err != nil {
			c.AbortWithStatusJSON(nethttp.StatusUnauthorized, dto.NewErrorResponse(string(domainerrors.ErrorCodeUnauthorized), "invalid token"))
			return
		}

		c.Set(claimsContextKey, claims)
		c.Next()
	}
}

func RequireRole(role domaintypes.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, ok := GetClaims(c)
		if !ok {
			c.AbortWithStatusJSON(nethttp.StatusUnauthorized, dto.NewErrorResponse(string(domainerrors.ErrorCodeUnauthorized), "authentication is required"))
			return
		}

		if claims.Role != role {
			c.AbortWithStatusJSON(nethttp.StatusForbidden, dto.NewErrorResponse(string(domainerrors.ErrorCodeForbidden), "operation is forbidden"))
			return
		}

		c.Next()
	}
}

func GetClaims(c *gin.Context) (*serviceports.AuthClaims, bool) {
	if c == nil {
		return nil, false
	}

	value, exists := c.Get(claimsContextKey)
	if !exists {
		return nil, false
	}

	claims, ok := value.(*serviceports.AuthClaims)
	return claims, ok
}

func extractBearerToken(header string) (string, bool) {
	header = strings.TrimSpace(header)
	if header == "" {
		return "", false
	}

	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", false
	}

	token := strings.TrimSpace(parts[1])
	if token == "" {
		return "", false
	}

	return token, true
}

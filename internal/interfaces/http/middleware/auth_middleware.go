package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"caramelo_core_api/internal/interfaces/http/response"
	"caramelo_core_api/internal/pkg/auth"
)

// AuthMiddleware validates the JWT token.
func AuthMiddleware(tokenService *auth.TokenService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.Error("Authorization header required", "UNAUTHORIZED"))
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.Error("Invalid authorization header format", "UNAUTHORIZED"))
			return
		}

		claims, err := tokenService.ValidateToken(parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.Error("Invalid token: "+err.Error(), "UNAUTHORIZED"))
			return
		}

		// Add claims to context for use in handlers
		c.Set("userID", claims.UserID)
		c.Set("role", claims.Role)
		c.Set("claims", claims)

		c.Next()
	}
}

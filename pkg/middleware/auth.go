package middleware

import (
	"context"
	"slices"
	"strings"

	"project-app-ecommerce-golang-tim-ubuntu/internal/data/repository"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"

	"github.com/gin-gonic/gin"
)

func Auth(config *utils.Config, repo *repository.AuthRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			utils.UnauthorizedResponse(c, "Authorization header required")
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			utils.UnauthorizedResponse(c, "Invalid authorization format")
			c.Abort()
			return
		}

		ctx := context.Background()
		if repo.IsTokenBlacklisted(ctx, tokenString) {
			utils.UnauthorizedResponse(c, "Token has been revoked")
			c.Abort()
			return
		}

		claims, err := utils.ValidateToken(tokenString, config)
		if err != nil {
			utils.UnauthorizedResponse(c, "Invalid or expired token")
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("email", claims.Email)
		c.Set("role_id", claims.RoleID)
		c.Set("role_code", claims.RoleCode)

		c.Next()
	}
}

func RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleCode, exists := c.Get("role_code")
		if !exists {
			utils.ForbiddenResponse(c, "Role not found in token")
			c.Abort()
			return
		}

		roleCodeStr := roleCode.(string)
		allowed := slices.Contains(allowedRoles, roleCodeStr)

		if !allowed {
			utils.ForbiddenResponse(c, "Insufficient permissions")
			c.Abort()
			return
		}

		c.Next()
	}
}

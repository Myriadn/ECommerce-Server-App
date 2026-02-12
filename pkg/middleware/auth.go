package middleware

import (
	"context"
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
		c.Set("role", claims.RoleCode)

		c.Next()
	}
}

func RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleID, exists := c.Get("role_id")
		if !exists {
			utils.ForbiddenResponse(c, "Role not found in token")
			c.Abort()
			return
		}

		roleIDStr := roleID.(string)
		allowed := false
		for _, role := range allowedRoles {
			if role == roleIDStr {
				allowed = true
				break
			}
		}

		if !allowed {
			utils.ForbiddenResponse(c, "Insufficient permissions")
			c.Abort()
			return
		}

		c.Next()
	}
}

func CheckRole(allowedRoles ...string) gin.HandlerFunc {
    return func(c *gin.Context) {
        userRoleInterface, exists := c.Get("role")
        if !exists {
            utils.ForbiddenResponse(c, "Role not found in context")
            c.Abort()
            return
        }

        userRole := userRoleInterface.(string)

        allowed := false
        for _, role := range allowedRoles {
            if role == userRole {
                allowed = true
                break
            }
        }

        if !allowed {
            utils.ForbiddenResponse(c, "You don't have access to this resource")
            c.Abort()
            return
        }

        c.Next()
    }
}
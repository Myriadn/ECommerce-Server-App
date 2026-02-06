package middleware

import (
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"

	"github.com/gin-gonic/gin"
)

// Auth middleware for JWT authentication
func Auth(c *gin.Context) {
	// TODO: Implement JWT validation
	utils.UnauthorizedResponse(c, "Authentication required")
	c.Abort()
}

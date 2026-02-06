package adaptor

import (
	"net/http"

	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) HealthCheck(c *gin.Context) {
	utils.SuccessResponse(c, http.StatusOK, "Service is healthy", gin.H{
		"status":  "ok",
		"service": "ecommerce-api",
	})
}

func (h *HealthHandler) Ping(c *gin.Context) {
	utils.SuccessResponse(c, http.StatusOK, "pong", gin.H{
		"timestamp": "ok",
	})
}

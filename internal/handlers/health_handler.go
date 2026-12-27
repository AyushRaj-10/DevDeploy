package handlers

import (
	"net/http"

	"github.com/AyushRaj-10/devdeploy/Server/internal/services"
	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	service *services.HealthService
}

func NewHealthHandler(service *services.HealthService) *HealthHandler {
	return &HealthHandler{
		service: service,
	}
}

func (h *HealthHandler) GetHealth(c *gin.Context) {
	response := h.service.GetHealth()

	c.JSON(http.StatusOK, response)
}

func (h *HealthHandler) GetRoot(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"application": "DevDeploy",
		"version":     "1.0.0",
	})
}

func (h *HealthHandler) GetVersion(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"version":     "1.0.0",
		"environment": "development",
	})
}

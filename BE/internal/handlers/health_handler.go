package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// HealthHandler handles health check requests
type HealthHandler struct{}

// NewHealthHandler creates a new health handler
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// HealthCheck handles GET /health
func (h *HealthHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"service":   "indico-test",
		"timestamp": "2024-01-01T00:00:00Z",
	})
}

// ReadyCheck handles GET /ready
func (h *HealthHandler) ReadyCheck(c *gin.Context) {
	// In a real application, you would check database connectivity,
	// external service dependencies, etc.
	c.JSON(http.StatusOK, gin.H{
		"status":    "ready",
		"service":   "indico-test",
		"timestamp": "2024-01-01T00:00:00Z",
	})
}

package health

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router gin.IRouter, handler *HealthHandler) {
	health := router.Group("/health")
	{
		health.GET("", handler.HealthCheck)
	}
}

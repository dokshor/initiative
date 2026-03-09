package httpserver

import (
	"github.com/fabianandressepulveda/initiative/internal/core/port"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, svc port.DashboardServicePort) {
	dashboard := NewDashboardHandler(svc)

	router.GET("/dashboard/:id", dashboard.Handle)
}

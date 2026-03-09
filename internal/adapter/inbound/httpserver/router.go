package httpserver

import (
	"github.com/dokshor/initiative/internal/core/port"
	"github.com/gin-gonic/gin"
)

func NewRouter(svc port.DashboardServicePort) *gin.Engine {
	router := gin.Default()
	router.SetTrustedProxies([]string{"*"})

	RegisterRoutes(router, svc)

	return router
}

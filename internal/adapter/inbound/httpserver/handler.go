package httpserver

import (
	"net/http"
	"strconv"

	"github.com/dokshor/initiative/internal/core/port"
	"github.com/gin-gonic/gin"
)

type dashboardJSON struct {
	ID               int     `json:"id"`
	FullName         string  `json:"full_name"`
	Status           string  `json:"status"`
	PendingTaskCount int     `json:"pending_task_count"`
	NextUrgentTask   *string `json:"next_urgent_task"`
	ErrorWarning     *string `json:"error_warning"`
}

type DashboardHandler struct {
	service port.DashboardServicePort
}

func NewDashboardHandler(svc port.DashboardServicePort) *DashboardHandler {
	return &DashboardHandler{service: svc}
}

func (h *DashboardHandler) Handle(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id must be a number"})
		return
	}

	if id < 1 || id > 8 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id must be between 1 and 8"})
		return
	}

	result, err := h.service.GetDashboard(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to retrieve dashboard data"})
		return
	}

	payload := dashboardJSON{
		ID:               result.ID,
		FullName:         result.FullName,
		Status:           result.Status,
		PendingTaskCount: result.PendingTaskCount,
	}

	if result.HasUrgentTask {
		payload.NextUrgentTask = &result.NextUrgentTask
	}

	if result.Warning != "" {
		payload.ErrorWarning = &result.Warning
	}

	c.JSON(http.StatusOK, payload)
}

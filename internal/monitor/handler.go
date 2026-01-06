package monitor

import (
	"net/http"
	"strconv"

	"github.com/emrecanterzi/ping-tracker/internal/errors"
	"github.com/emrecanterzi/ping-tracker/internal/user"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type MonitorHandler struct {
	monitorService MonitorService
}

func NewMonitorHandler(monitorService MonitorService) *MonitorHandler {
	return &MonitorHandler{monitorService: monitorService}
}

func (h *MonitorHandler) RegisterRoutes(router *gin.RouterGroup) {
	monitorGroup := router.Group("/monitor")

	monitorGroup.GET("/", h.GetAllMonitors)
	monitorGroup.POST("/", h.CreateMonitor)

	monitorGroup.GET("/:id", h.GetMonitorById)
	monitorGroup.PATCH("/:id", h.UpdateMonitor)
	monitorGroup.DELETE("/:id", h.DeleteMonitor)

	monitorGroup.GET("/:id/results", h.GetCheckResultsByMonitorId)
}

func (h *MonitorHandler) CreateMonitor(c *gin.Context) {
	req := &CreateMonitorRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusBadRequest, errors.NewBadRequest("invalid request"))
		return
	}

	user := c.MustGet("user").(*user.User)

	monitor, err := h.monitorService.CreateMonitor(c.Request.Context(), user.Id, req.Name, req.URL, req.Interval, req.Timeout)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errors.NewInternal(err))
		return
	}

	c.JSON(http.StatusCreated, MonitorCreateResponse{Monitor: monitor.ToResponse()})
}

func (h *MonitorHandler) GetMonitorById(c *gin.Context) {
	id := c.Param("id")
	idUUId, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, errors.NewBadRequest("invalid id"))
		return
	}
	user := c.MustGet("user").(*user.User)

	monitor, err := h.monitorService.GetMonitorById(c.Request.Context(), user.Id, idUUId)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			c.JSON(appErr.Code, appErr)
			return
		}
		c.JSON(http.StatusInternalServerError, errors.NewInternal(err))
		return
	}

	c.JSON(http.StatusOK, GetMonitorResponse{Monitor: monitor.ToResponse()})
}

func (h *MonitorHandler) GetAllMonitors(c *gin.Context) {
	user := c.MustGet("user").(*user.User)

	monitors, err := h.monitorService.GetAllMonitors(c.Request.Context(), user.Id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errors.NewInternal(err))
		return
	}

	monitorsListResponse := &MonitorListResponse{}
	for _, monitor := range monitors {
		monitorsListResponse.Monitors = append(monitorsListResponse.Monitors, monitor.ToResponse())
	}

	c.JSON(http.StatusOK, monitorsListResponse)
}

func (h *MonitorHandler) UpdateMonitor(c *gin.Context) {
	id := c.Param("id")
	idUUId, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, errors.NewBadRequest("invalid id"))
		return
	}
	user := c.MustGet("user").(*user.User)
	req := &UpdateMonitorRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusBadRequest, errors.NewBadRequest("invalid request"))
		return
	}
	monitor, err := h.monitorService.UpdateMonitor(c.Request.Context(), user.Id, idUUId, req.Name, req.URL, req.Interval, req.Timeout)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errors.NewInternal(err))
		return
	}

	c.JSON(http.StatusOK, MonitorCreateResponse{Monitor: monitor.ToResponse()})
}

func (h *MonitorHandler) DeleteMonitor(c *gin.Context) {
	id := c.Param("id")
	idUUId, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, errors.NewBadRequest("invalid id"))
		return
	}
	user := c.MustGet("user").(*user.User)

	err = h.monitorService.DeleteMonitor(c.Request.Context(), user.Id, idUUId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errors.NewInternal(err))
		return
	}

	c.JSON(http.StatusNoContent, gin.H{"message": "monitor deleted successfully"})
}

func (h *MonitorHandler) GetCheckResultsByMonitorId(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, errors.NewBadRequest("limit is not set"))
		return
	}
	if limit > 50 {
		c.JSON(http.StatusBadRequest, errors.NewBadRequest("limit cannot be bigger than 50"))
		return
	}
	monitorId := c.Param("id")
	monitorUUID, err := uuid.Parse(monitorId)
	if err != nil {
		c.JSON(http.StatusBadRequest, errors.NewBadRequest("invalid id"))
		return
	}

	user := c.MustGet("user").(*user.User)

	results, err := h.monitorService.GetCheckResultsByMonitorId(c.Request.Context(), user.Id, monitorUUID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errors.NewInternal(err))
		return
	}

	getCheckResultsResponse := &GetCheckResultsResponse{}
	for _, result := range results {
		getCheckResultsResponse.Results = append(getCheckResultsResponse.Results, result.ToResponse())
	}

	c.JSON(http.StatusOK, getCheckResultsResponse)

}

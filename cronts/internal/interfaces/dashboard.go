package interfaces

import (
	"net/http"

	"github.com/cherish-career/cronts/cronts/internal/biz"
	"github.com/cherish-career/cronts/cronts/internal/response"
	"github.com/gin-gonic/gin"
)

func (h *Handler) Dashboard(c *gin.Context) {
	var q biz.DashboardQuery
	if err := c.ShouldBindQuery(&q); err != nil || (q.View == "timers" && q.Status > 2) {
		response.Fail(c, response.ParamError, nil)
		return
	}
	result, err := h.crontsService.Dashboard(c.Request.Context(), q)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "dashboard query failed"})
		return
	}
	response.Success(c, result)
}

func (h *Handler) PauseTimer(c *gin.Context) {
	var req struct {
		App     string `json:"app" binding:"required,max=128"`
		TimerID int64  `json:"timerId" binding:"min=1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.ParamError, nil)
		return
	}
	if err := h.crontsService.PauseTimer(c.Request.Context(), req.App, req.TimerID); err != nil {
		response.Fail(c, response.PauseTimerError, nil)
		return
	}
	response.Success(c, nil)
}

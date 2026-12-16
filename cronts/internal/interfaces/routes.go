// routes.go

package interfaces

import (
	"bytes"
	"context"
	"github.com/BitofferHub/pkg/constant"
	engine "github.com/BitofferHub/pkg/middlewares/gin"
	"github.com/BitofferHub/pkg/middlewares/log"
	"github.com/cherish-career/cronts/cronts/internal/service"
	"github.com/gin-gonic/gin"
	"io/ioutil"
	"time"
)

type Handler struct {
	crontsService *service.CrontsService
}

func NewHandler(s *service.CrontsService) *Handler {
	return &Handler{
		crontsService: s,
	}
}

func NewRouter(h *Handler) *gin.Engine {
	r := engine.NewEngine(engine.WithLogger(false))
	// 使用gin中间件
	r.GET("/healthz", func(c *gin.Context) { c.String(200, "ok") })
	r.Use(InfoLog())
	project := r.Group("cronts")
	project.POST("/createTimer", h.CreateTimer)
	project.GET("/enableTimer", h.EnableTimer)
	project.GET("/dashboard", h.Dashboard)
	project.POST("/pauseTimer", h.PauseTimer)
	project.POST("/callback", h.TestCallback)
	return r
}

// InfoLog
//
//	@Author <a href="https://github.com/cherish-career">cherish-career</a>
//	@Description: gin middleware for log request and reply
//	@return gin.HandlerFunc
func InfoLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		beginTime := time.Now()
		// ***** 1. get request body ****** //
		traceID := c.Request.Header.Get(constant.TraceID)
		body, _ := ioutil.ReadAll(c.Request.Body)
		c.Request.Body.Close() //  must close
		c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(body))
		// ***** 2. set requestID for goroutine ctx ****** //
		// duration := float64(time.Since(beginTime)) / float64(time.Second)
		ctx := context.WithValue(context.Background(), constant.TraceID, traceID)
		log.InfoContextf(ctx, "ReqPath[%s]-Cost[%v]\n", c.Request.URL.Path, time.Since(beginTime))
	}
}

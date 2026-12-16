package main

import (
	"github.com/BitofferHub/pkg/constant"
	"github.com/BitofferHub/pkg/middlewares/discovery"
	"github.com/cherish-career/cronts/gateway/internal/conf"
	"github.com/gin-gonic/gin"
	"net/http"
	"net/http/httputil"
	"net/url"
)

func Forward(c *gin.Context) {
	action, _ := c.Params.Get("action")
	if _, ok := conf.Routes[action]; !ok {
		c.JSON(http.StatusNotFound, "")
		return
	}
	route := conf.Routes[action]
	ds := discovery.GetServiceDiscovery(route.Host)
	if ds == nil {
		c.AbortWithStatus(http.StatusServiceUnavailable)
		return
	}
	target, err := url.Parse(ds.GetHttpEndPoint())
	if err != nil || target.Host == "" {
		c.AbortWithStatus(http.StatusServiceUnavailable)
		return
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	c.Request.Header.Set(constant.UserID, c.GetString("userID"))
	c.Request.Header.Del("Authorization")
	c.Request.URL.Path = route.Uri
	c.Request.URL.RawPath = ""
	proxy.ServeHTTP(c.Writer, c.Request)
}

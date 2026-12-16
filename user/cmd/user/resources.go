package main

import (
	"github.com/BitofferHub/pkg/middlewares/discovery"
	zaplog "github.com/BitofferHub/pkg/middlewares/log"
	"github.com/cherish-career/cronts/user/internal/conf"
	"github.com/cherish-career/cronts/user/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/go-kratos/kratos/v2/transport/http"
)

// CreateHttpSvr
//
//	@Author <a href="https://github.com/cherish-career">cherish-career</a>
//	@Description:  create gin http handler
//	@return *http.Server
func CreateHttpSvr(c *conf.Server, users *service.UserService) *http.Server {
	router := gin.New()
	router.Use(gin.Recovery())

	// 使用gin中间件
	router.GET("/healthz", func(c *gin.Context) { c.String(200, "ok") })
	router.Use(InfoLog())
	router.GET("/get_user_info", func(c *gin.Context) { GetUserInfo(c, users) })
	httpSrv := http.NewServer(http.Address(c.Http.Addr))
	httpSrv.HandlePrefix("/", router)
	return httpSrv
}

// InitResource
//
//	@Author <a href="https://github.com/cherish-career">cherish-career</a>
//	@Description: 初始化资源
//	@param conf
func InitResource(conf *conf.Bootstrap) {
	discovery.NewRegistrar([]string{conf.Micro.Lb.GetAddr()})
	zaplog.Init(
		zaplog.WithLogPath("./log/"),
		zaplog.WithLogLevel("info"),
		zaplog.WithFileName("user.log"),
		zaplog.WithMaxBackups(3),
		zaplog.WithMaxSize(10),
	)
}

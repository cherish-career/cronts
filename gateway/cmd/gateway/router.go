package main

import (
	"crypto/rand"
	"strconv"
	"time"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/cherish-career/cronts/gateway/internal/conf"
	"github.com/cherish-career/cronts/gateway/rpc"
	"github.com/gin-gonic/gin"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport/http"
)

// jwt中payload的数据
type User struct {
	UserName string
	UserID   string
}

// 用于接受登录的用户名与密码
type login struct {
	Username string `form:"username" json:"username" binding:"required"`
	Password string `form:"password" json:"password" binding:"required"`
}

var identityKey = "jwtid"

func GetAuthMiddleware() *jwt.GinJWTMiddleware {
	// the jwt middleware
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		panic(err)
	}
	authMiddleware, err := jwt.New(&jwt.GinJWTMiddleware{
		Realm:            "cronts", //标识
		SigningAlgorithm: "HS256",  //加密算法
		Key:              key,      //密钥
		Timeout:          time.Hour,
		MaxRefresh:       time.Hour,   //刷新最大延长时间
		IdentityKey:      identityKey, //指定cookie的id
		PayloadFunc: func(data interface{}) jwt.MapClaims { //负载，这里可以定义返回jwt中的payload数据
			if u, ok := data.(*User); ok {
				return jwt.MapClaims{
					identityKey: u.UserID,
				}
			}
			return jwt.MapClaims{}
		},
		IdentityHandler: func(c *gin.Context) interface{} {
			claims := jwt.ExtractClaims(c)
			id, _ := claims[identityKey].(string)
			return &User{UserID: id}
		},
		Authenticator: Authenticator, //在这里可以写我们的登录验证逻辑
		Authorizator: func(data interface{}, c *gin.Context) bool { //当用户通过token请求受限接口时，会经过这段逻辑
			if v, ok := data.(*User); ok && v.UserID != "" {
				c.Set("userID", v.UserID)
				return true
			}
			return false
		},
		Unauthorized: func(c *gin.Context, code int, message string) { //错误时响应
			c.JSON(code, gin.H{
				"code":    code,
				"message": message,
			})
		},
		// 指定从哪里获取token 其格式为："<source>:<name>" 如有多个，用逗号隔开
		TokenLookup:   "header: Authorization, query: token, cookie: jwt",
		TokenHeadName: "Bearer",
		TimeFunc:      time.Now,
	})

	if err != nil {
		log.Fatal("JWT Error:" + err.Error())
	}

	return authMiddleware
}

func CreateHttpSvr(c *conf.Server) *http.Server {
	router := gin.New()
	router.Use(gin.Recovery())
	registerConsole(router)
	router.GET("/info", func(c *gin.Context) {
		c.JSON(200, gin.H{"service": "cronts", "maintainer": "https://github.com/cherish-career", "health": "/healthz", "login": "POST /login"})
	})
	router.GET("/healthz", func(c *gin.Context) { c.String(200, "ok") })
	authMiddleware := GetAuthMiddleware()
	router.POST("/login", authMiddleware.LoginHandler)
	router.Use(authMiddleware.MiddlewareFunc())
	router.Any("/api/*action", Forward)
	router.Any("/bitstorm/*action", Forward) // 兼容旧客户端

	router.GET("/get_user_info", func(ctx *gin.Context) {
		id, err := strconv.ParseInt(ctx.GetString("userID"), 10, 64)
		if err != nil {
			ctx.AbortWithStatus(401)
			return
		}
		userName, err := rpc.GetUserInfo(ctx.Request.Context(), id)
		if err != nil {
			ctx.AbortWithStatus(502)
			return
		}
		ctx.JSON(200, gin.H{"welcome": userName})
	})
	httpSrv := http.NewServer(http.Address(c.Http.Addr), http.Timeout(c.Http.Timeout.AsDuration()))
	httpSrv.HandlePrefix("/", router)
	return httpSrv
}

func Authenticator(c *gin.Context) (interface{}, error) {
	var loginVals login
	if err := c.ShouldBind(&loginVals); err != nil {
		return "", jwt.ErrMissingLoginValues
	}
	userName := loginVals.Username
	password := loginVals.Password

	userData, err := rpc.GetUserInfoByName(c.Request.Context(), userName)
	if err == nil && userData != nil && userData.UserID != "" && userData.Pwd == password {
		return &User{
			UserName: userName,
			UserID:   userData.UserID,
		}, nil
	}
	return nil, jwt.ErrFailedAuthentication
}

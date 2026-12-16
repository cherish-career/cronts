package server

import (
	"context"
	"fmt"
	"github.com/BitofferHub/pkg/constant"
	log "github.com/BitofferHub/pkg/middlewares/log"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/metadata"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
	"time"
)

// MiddlewareTraceID
//
//	@Author <a href="https://github.com/cherish-career">cherish-career</a>
//	@Description: kratos middleware for traceID
//	@return middleware.Middleware
func MiddlewareTraceID() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			if md, ok := metadata.FromServerContext(ctx); ok {
				traceID := md.Get(fmt.Sprintf("x-md-global-%s", constant.TraceID))
				ctx = context.WithValue(ctx, constant.TraceID, traceID)
				log.InfoContextf(ctx, "traceID %s", traceID)
			}
			return handler(ctx, req)
		}
	}
}

// MiddlewareLog
//
//	@Author <a href="https://github.com/cherish-career">cherish-career</a>
//	@Description: server logging middleware.
//	@return middleware.Middleware
func MiddlewareLog() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			var (
				code      int32
				reason    string
				kind      string
				operation string
			)
			if info, ok := transport.FromServerContext(ctx); ok {
				kind = info.Kind().String()
				operation = info.Operation()
			}
			begin := time.Now()
			reply, err = handler(ctx, req)
			if se := errors.FromError(err); se != nil {
				code = se.Code
				reason = se.Reason
			}
			log.InfoContextf(ctx, "component:%s, operation:%s, code:%d, reason:%s, cost:%v", kind, operation, code, reason, time.Since(begin))

			return
		}
	}
}

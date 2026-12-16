//go:build wireinject

package main

import (
	"github.com/cherish-career/cronts/user/internal/biz"
	"github.com/cherish-career/cronts/user/internal/conf"
	"github.com/cherish-career/cronts/user/internal/data"
	"github.com/cherish-career/cronts/user/internal/server"
	"github.com/cherish-career/cronts/user/internal/service"
	"github.com/go-kratos/kratos/v2"
	"github.com/google/wire"
)

// wireApp initializes the user service.
func wireApp(*conf.Bootstrap) (*kratos.App, func(), error) {
	panic(wire.Build(wire.FieldsOf(new(*conf.Bootstrap), "Data", "Server", "Micro"),
		data.NewData, data.NewUserRepo, biz.NewUserUsecase, service.NewUserService,
		server.NewGRPCServer, CreateHttpSvr, newApp))
}

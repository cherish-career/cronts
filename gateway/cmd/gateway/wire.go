//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package main

import (
	"github.com/cherish-career/cronts/gateway/internal/biz"
	"github.com/cherish-career/cronts/gateway/internal/conf"
	"github.com/cherish-career/cronts/gateway/internal/data"
	"github.com/cherish-career/cronts/gateway/internal/server"
	"github.com/cherish-career/cronts/gateway/internal/service"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
)

// wireApp init kratos application.
func wireApp(*conf.Server, *conf.Data, log.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(server.NewGRPCServer, CreateHttpSvr, data.ProviderSet, biz.ProviderSet, service.ProviderSet, newApp))
}

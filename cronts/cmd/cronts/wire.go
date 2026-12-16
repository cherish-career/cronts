//go:build wireinject

// The build tag makes sure the stub is not built in the final build.
package main

import (
	"github.com/cherish-career/cronts/cronts/internal/biz"
	"github.com/cherish-career/cronts/cronts/internal/conf"
	"github.com/cherish-career/cronts/cronts/internal/data"
	"github.com/cherish-career/cronts/cronts/internal/interfaces"
	"github.com/cherish-career/cronts/cronts/internal/server"
	"github.com/cherish-career/cronts/cronts/internal/service"
	"github.com/cherish-career/cronts/cronts/internal/task"
	"github.com/go-kratos/kratos/v2"
	"github.com/google/wire"
)

// wireApp
//
//	@Author <a href="https://github.com/cherish-career">cherish-career</a>
//	@Description: wireApp init kratos application.
//	@param *conf.Server
//	@param *conf.Data
//	@return *kratos.App
//	@return func()
//	@return error
func wireApp(*conf.Server, *conf.Data) (*kratos.App, func(), error) {
	panic(wire.Build(
		server.ProviderSet,
		data.ProviderSet,
		biz.ProviderSet,
		service.ProviderSet,
		interfaces.ProviderSet,
		task.ProviderSet,
		newApp))
}

package service

import (
	pb "github.com/cherish-career/cronts/cronts/api/cronts/v1"
	"github.com/cherish-career/cronts/cronts/internal/biz"
	"github.com/google/wire"
)

// ProviderSet is service providers.
var ProviderSet = wire.NewSet(NewCrontsService)

type CrontsService struct {
	pb.UnimplementedCrontsServer
	timerUC     *biz.CrontsUseCase
	schedulerUC *biz.SchedulerUseCase
	migratorUC  *biz.MigratorUseCase
}

func NewCrontsService(timerUC *biz.CrontsUseCase, schedulerUC *biz.SchedulerUseCase, migratorUC *biz.MigratorUseCase) *CrontsService {
	return &CrontsService{timerUC: timerUC, schedulerUC: schedulerUC, migratorUC: migratorUC}
}

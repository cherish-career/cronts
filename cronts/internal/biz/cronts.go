package biz

import (
	"context"
	"fmt"
	"github.com/BitofferHub/pkg/middlewares/lock"
	"github.com/BitofferHub/pkg/middlewares/log"
	"github.com/cherish-career/cronts/cronts/internal/conf"
	"github.com/cherish-career/cronts/cronts/internal/constant"
	"github.com/cherish-career/cronts/cronts/internal/utils"
	"time"
)

const defaultEnableGapSeconds = 3

// 表定义也需要放在biz层, 还是为了解耦biz与data层
type Timer struct {
	TimerId         int64 `gorm:"column:id;primaryKey;autoIncrement"`
	App             string
	Name            string
	Status          int
	Cron            string
	NotifyHTTPParam string     `gorm:"column:notify_http_param;NOT NULL" json:"notify_http_param,omitempty"` // Http 回调参数
	CreateTime      *time.Time `gorm:"column:create_time;default:null"`
	ModifyTime      *time.Time `gorm:"column:modify_time;default:null"`
}

// TableName 表名
func (p *Timer) TableName() string {
	return "cronts"
}

func (t *Timer) BatchTasksFromTimer(executeTimes []time.Time) []*TimerTask {
	tasks := make([]*TimerTask, 0, len(executeTimes))
	for _, executeTime := range executeTimes {
		tasks = append(tasks, &TimerTask{
			App:      t.App,
			TimerID:  t.TimerId,
			Status:   constant.NotRunned.ToInt(),
			RunTimer: executeTime.UnixMilli(),
		})
	}
	return tasks
}

// TimerRepo is a Greater timerRepo.
type TimerRepo interface {
	Dashboard(context.Context, DashboardQuery) (*Dashboard, error)
	Pause(context.Context, string, int64) error
	Save(context.Context, *Timer) (*Timer, error)
	Update(context.Context, *Timer) (*Timer, error)
	FindByID(context.Context, int64) (*Timer, error)
	FindByStatus(context.Context, int) ([]*Timer, error)
	Delete(context.Context, int64) error
}

type CrontsUseCase struct {
	confData  *conf.Data
	timerRepo TimerRepo
	taskRepo  TimerTaskRepo
	taskCache TaskCache
	tm        Transaction
	muc       *MigratorUseCase
}

func NewCrontsUseCase(confData *conf.Data, timerRepo TimerRepo, taskRepo TimerTaskRepo, taskCache TaskCache, tm Transaction, muc *MigratorUseCase) *CrontsUseCase {
	return &CrontsUseCase{confData: confData, timerRepo: timerRepo, taskRepo: taskRepo, taskCache: taskCache, tm: tm, muc: muc}
}

func (uc *CrontsUseCase) CreateTimer(ctx context.Context, g *Timer) (*Timer, error) {
	return uc.timerRepo.Save(ctx, g)
}

func (uc *CrontsUseCase) EnableTimer(ctx context.Context, app string, timerId int64) error {
	// 限制激活和去激活频次
	locker := lock.NewRedisLock(utils.GetEnableLockKey(app),
		lock.WithExpireSeconds(defaultEnableGapSeconds),
		lock.WithWatchDogMode())
	err := locker.Lock(ctx)
	if err != nil {
		log.InfoContextf(ctx, "激活/去激活操作过于频繁，请稍后再试！", err.Error())
		return err
	}
	defer func() {
		if err := locker.Unlock(ctx); err != nil {
			log.ErrorContextf(ctx, "EnableTimer 自动解锁失败: %v", err)
		}
	}()

	// 开启事务
	return uc.tm.InTx(ctx, func(ctx context.Context) error {
		// 1. 数据库获取Timer
		timer, err := uc.timerRepo.FindByID(ctx, timerId)
		if err != nil {
			log.ErrorContextf(ctx, "激活失败，timer不存在：timerId, err: %v", err)
			return err
		}

		if timer.App != app {
			return fmt.Errorf("timer %d does not belong to this app", timerId)
		}

		// 2. 校验状态
		if timer.Status != constant.Unabled.ToInt() {
			return fmt.Errorf("Timer非Unable状态，激活失败，timerId:: %d", timerId)
		}

		// 修改timer为激活状态
		timer.Status = constant.Enabled.ToInt()
		_, err = uc.timerRepo.Update(ctx, timer)
		if err != nil {
			log.ErrorContextf(ctx, "激活失败，timer不存在：timerId, err: %v", err)
			return err
		}

		// 迁移数据
		if err := uc.muc.MigratorTimer(ctx, timer); err != nil {
			log.ErrorContextf(ctx, "迁移timer失败: %v", err)
			return err
		}
		return nil
	})
}

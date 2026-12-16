package biz

import (
	"context"
	"time"

	"github.com/cherish-career/cronts/cronts/internal/constant"
	"github.com/cherish-career/cronts/cronts/internal/utils"
)

const PageSize = 10

type DashboardQuery struct {
	View    string `form:"view,default=timers" binding:"oneof=timers runs"`
	Search  string `form:"search" binding:"max=256"`
	Status  int    `form:"status" binding:"min=0,max=3"`
	Page    int    `form:"page,default=1" binding:"min=1,max=1000000"`
	TimerID int64  `form:"timerId" binding:"min=0"`
}

type Stats struct {
	Total     int64 `json:"total"`
	Active    int64 `json:"active"`
	Succeeded int64 `json:"succeeded"`
	Failed    int64 `json:"failed"`
}

// Only expose scheduling metadata. Callback headers, URLs and payloads may contain secrets.
type TimerRow struct {
	ID     int64      `json:"id"`
	App    string     `json:"app"`
	Name   string     `json:"name"`
	Cron   string     `json:"cron"`
	Status int        `json:"status"`
	Next   *time.Time `json:"next" gorm:"-"`
}

type RunRow struct {
	TaskID   int64  `json:"taskId"`
	TimerID  int64  `json:"timerId"`
	App      string `json:"app"`
	Name     string `json:"name"`
	Status   int    `json:"status"`
	RunTimer int64  `json:"runTimer"`
	CostTime int64  `json:"costTime"`
	Output   string `json:"output"`
}

type Dashboard struct {
	Stats    Stats      `json:"stats"`
	Count    int64      `json:"count"`
	PageSize int        `json:"pageSize"`
	Timers   []TimerRow `json:"timers"`
	Runs     []RunRow   `json:"runs"`
}

func (uc *CrontsUseCase) Dashboard(ctx context.Context, q DashboardQuery) (*Dashboard, error) {
	d, err := uc.timerRepo.Dashboard(ctx, q)
	if err != nil {
		return nil, err
	}
	for i := range d.Timers {
		t := &d.Timers[i]
		if t.Status == constant.Enabled.ToInt() {
			if next, err := utils.NextFromNow(t.Cron); err == nil {
				t.Next = &next
			}
		}
	}
	return d, nil
}

func (uc *CrontsUseCase) PauseTimer(ctx context.Context, app string, id int64) error {
	return uc.timerRepo.Pause(ctx, app, id)
}

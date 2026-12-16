package data

import (
	"context"
	"strings"
	"time"

	"github.com/cherish-career/cronts/cronts/internal/biz"
	"github.com/cherish-career/cronts/cronts/internal/constant"
	"gorm.io/gorm"
)

func (r *crontsRepo) Dashboard(ctx context.Context, q biz.DashboardQuery) (*biz.Dashboard, error) {
	db := r.data.DB(ctx).WithContext(ctx)
	d := &biz.Dashboard{PageSize: biz.PageSize, Timers: []biz.TimerRow{}, Runs: []biz.RunRow{}}
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	err := db.Raw(`SELECT
		(SELECT COUNT(*) FROM cronts) AS total,
		(SELECT COUNT(*) FROM cronts WHERE status = ?) AS active,
		COUNT(CASE WHEN status = ? THEN 1 END) AS succeeded,
		COUNT(CASE WHEN status = ? THEN 1 END) AS failed
		FROM timer_task WHERE run_timer >= ? AND run_timer < ?`,
		constant.Enabled, constant.Successed, constant.Failed, start.UnixMilli(), start.AddDate(0, 0, 1).UnixMilli()).
		Scan(&d.Stats).Error
	if err != nil {
		return nil, err
	}

	query := db.Table("cronts AS t")
	if q.View == "runs" {
		query = query.Joins("JOIN timer_task AS r ON r.timer_id = t.id").
			Where("r.status <> ?", constant.NotRunned)
		if q.Status != 0 {
			query = query.Where("r.status = ?", q.Status)
		}
	} else if q.Status != 0 {
		query = query.Where("t.status = ?", q.Status)
	}
	if q.TimerID != 0 {
		query = query.Where("t.id = ?", q.TimerID)
	}
	if search := strings.TrimSpace(q.Search); search != "" {
		query = query.Where("(LOCATE(?, t.name) > 0 OR LOCATE(?, t.app) > 0)", search, search)
	}
	if err := query.Count(&d.Count).Error; err != nil {
		return nil, err
	}
	query = query.Limit(d.PageSize).Offset((q.Page - 1) * d.PageSize)
	if q.View == "runs" {
		err = query.Select("r.task_id, r.timer_id, t.name, t.app, r.status, r.run_timer, r.cost_time, r.output").
			Order("r.run_timer DESC, r.task_id DESC").Scan(&d.Runs).Error
	} else {
		err = query.Select("t.id, t.name, t.app, t.cron, t.status").
			Order("t.id DESC").Scan(&d.Timers).Error
	}
	return d, err
}

func (r *crontsRepo) Pause(ctx context.Context, app string, id int64) error {
	return r.data.DB(ctx).WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&biz.Timer{}).Where("id = ? AND app = ? AND status = ?", id, app, constant.Enabled).
			Update("status", constant.Unabled)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return gorm.ErrRecordNotFound
		}
		// Cached entries cannot be claimed without their pending DB rows.
		// Keep in-flight callbacks and all execution history intact.
		return tx.Where("timer_id = ? AND status = ?", id, constant.NotRunned).Delete(&biz.TimerTask{}).Error
	})
}

package biz

import (
	"context"
	"testing"
	"time"

	"github.com/cherish-career/cronts/cronts/internal/conf"
	"github.com/cherish-career/cronts/cronts/internal/utils"
)

type rangeRecorder struct {
	TaskCache
	ranges [][2]int64
}

func (r *rangeRecorder) GetTasksByTime(_ context.Context, _ string, start, end int64) ([]*TimerTask, error) {
	r.ranges = append(r.ranges, [2]int64{start, end})
	return nil, nil
}

func TestCatchUpPreviousMinute(t *testing.T) {
	minute := time.Now().Truncate(time.Minute).Add(-time.Minute)
	cache := &rangeRecorder{}
	trigger := &TriggerUseCase{
		confData:  &conf.Data{Trigger: &conf.Trigger{ZrangeGapSeconds: 1}},
		taskCache: cache,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	completed := false
	if err := trigger.Work(ctx, utils.GetSliceMsgKey(minute, 0), func() { completed = true }); err != nil {
		t.Fatal(err)
	}
	want := [2]int64{minute.UnixMilli(), minute.Add(time.Minute).UnixMilli()}
	if !completed || len(cache.ranges) != 1 || cache.ranges[0] != want {
		t.Fatalf("got ranges %v, completed=%v, want %v", cache.ranges, completed, want)
	}
}

package service

import (
	"context"
)

func (s *CrontsService) ScheduleTask(ctx context.Context) error {
	return s.schedulerUC.Work(ctx)
}

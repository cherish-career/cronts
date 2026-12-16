package service

import (
	"context"
)

func (s *CrontsService) MigratorTimer(ctx context.Context) error {
	return s.migratorUC.BatchMigratorTimer(ctx)
}

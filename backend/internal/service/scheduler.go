package service

import (
	"context"
	"log/slog"
	"time"
)

type Scheduler struct {
	interval time.Duration
	job      func(context.Context) error
	logger   *slog.Logger
}

func NewScheduler(interval time.Duration, job func(context.Context) error, logger *slog.Logger) *Scheduler {
	return &Scheduler{
		interval: interval,
		job:      job,
		logger:   logger,
	}
}

func (s *Scheduler) Start(ctx context.Context) {
	if s.interval <= 0 {
		return
	}

	go func() {
		s.runOnce(ctx)

		ticker := time.NewTicker(s.interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.runOnce(ctx)
			}
		}
	}()
}

func (s *Scheduler) runOnce(ctx context.Context) {
	jobCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	if err := s.job(jobCtx); err != nil {
		s.logger.Error("scheduled job failed", "error", err)
	}
}

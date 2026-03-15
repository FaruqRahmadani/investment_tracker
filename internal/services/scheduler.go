package services

import (
	"context"
	"log/slog"
	"time"
)

// SchedulerDependencies wires dependencies for Scheduler construction.
type SchedulerDependencies struct {
	Logger  *slog.Logger
	Tracker *TrackerService
	Mode    string
	Every   time.Duration
}

// Scheduler runs periodic price updates using a TrackerService.
type Scheduler struct {
	logger  *slog.Logger
	tracker *TrackerService
	mode    string
	every   time.Duration
}

// NewScheduler constructs a Scheduler.
func NewScheduler(dep SchedulerDependencies) *Scheduler {
	return &Scheduler{
		logger:  dep.Logger,
		tracker: dep.Tracker,
		mode:    dep.Mode,
		every:   dep.Every,
	}
}

// Start begins the periodic update loop and returns immediately.
func (s *Scheduler) Start(ctx context.Context) {
	ticker := time.NewTicker(s.every)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_, err := s.tracker.Update(ctx, s.mode)
				if err != nil {
					s.logger.Error("scheduled update failed", "error", err)
				}
			}
		}
	}()
}

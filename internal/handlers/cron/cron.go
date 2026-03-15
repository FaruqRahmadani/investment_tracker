// Package cron provides scheduling and registration for background jobs.
package cron

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/FaruqRahmadani/investment_tracker/configs"
	"github.com/FaruqRahmadani/investment_tracker/internal/services"
)

// Dependencies holds required components for cron jobs.
type Dependencies struct {
	Logger  *slog.Logger
	Config  configs.Schema
	Tracker services.Tracker
}

// Controller groups cron job handlers.
type Controller struct {
	dep Dependencies
}

// NewController constructs a Controller.
func NewController(dep Dependencies) *Controller {
	return &Controller{dep: dep}
}

// JobSpec describes a cron job configuration.
type JobSpec struct {
	Name       string
	Every      time.Duration
	RunOnStart bool
	Handler    func(ctx context.Context) error
}

// RegisterCron registers and starts cron jobs.
func RegisterCron(ctx context.Context, c *Controller) bool {
	return RegisterRoutes(ctx, c)
}

// RegisterRoutes registers and starts cron jobs.
func RegisterRoutes(ctx context.Context, c *Controller) bool {
	jobs := []JobSpec{
		registerCron(
			"update-cache",
			time.Duration(c.dep.Config.Cron.UpdatePrice.EveryMinutes)*time.Minute,
			c.dep.Config.Cron.UpdatePrice.RunOnStart,
			c.UpdateCache,
		),
	}
	return startJobs(ctx, c.dep.Logger, jobs)
}

func registerCron(name string, every time.Duration, runOnStart bool, handler func(ctx context.Context) error) JobSpec {
	return JobSpec{
		Name:       name,
		Every:      every,
		RunOnStart: runOnStart,
		Handler:    handler,
	}
}

func startJobs(ctx context.Context, logger *slog.Logger, jobs []JobSpec) bool {
	started := false

	for _, job := range jobs {
		if job.Handler == nil {
			continue
		}

		if job.RunOnStart {
			go func(j JobSpec) {
				if err := j.Handler(ctx); err != nil && !errors.Is(err, context.Canceled) {
					logger.Error("cron job failed", "job", j.Name, "error", err)
				}
			}(job)
		}

		if job.Every <= 0 {
			continue
		}

		started = true
		logger.Info("cron job scheduled", "job", job.Name, "every", job.Every.String())
		ticker := time.NewTicker(job.Every)
		go func(j JobSpec, t *time.Ticker) {
			defer t.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-t.C:
					if err := j.Handler(ctx); err != nil && !errors.Is(err, context.Canceled) {
						logger.Error("cron job failed", "job", j.Name, "error", err)
					}
				}
			}
		}(job, ticker)
	}

	return started
}

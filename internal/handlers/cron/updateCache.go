package cron

import (
	"context"
	"errors"
)

// UpdateCache triggers a cache refresh using the configured update mode.
func (c *Controller) UpdateCache(ctx context.Context) error {
	_, err := c.dep.Tracker.Update(ctx, c.dep.Config.Cron.UpdatePrice.Mode)
	if err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}

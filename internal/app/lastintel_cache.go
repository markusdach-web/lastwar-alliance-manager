package app

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

const (
	lastIntelCacheAge   = 12 * time.Hour   // how long one answer is shown
	lastIntelCacheRetry = 10 * time.Minute // after a failed fetch
)

// lastIntelCache keeps lastintel's last answer about one server in memory. Each is a single
// call, so a restart just asks again, and nothing about other alliances reaches the database.
type lastIntelCache[T any] struct {
	sync.Mutex
	server    int
	value     *T
	fetched   time.Time
	attempted time.Time
}

// get returns the answer and when it was fetched. A failed fetch keeps the older answer; nil
// means there is none.
func (c *lastIntelCache[T]) get(ctx context.Context, server int, now time.Time, fetch func(context.Context, int) (*T, error)) (*T, time.Time) {
	c.Lock()
	defer c.Unlock()
	if c.server != server {
		c.server, c.value, c.fetched, c.attempted = server, nil, time.Time{}, time.Time{}
	}
	if now.Sub(c.fetched) >= lastIntelCacheAge && now.Sub(c.attempted) >= lastIntelCacheRetry {
		c.attempted = now
		// Not the request's own cancellation: whoever leaves the page would fail it for everyone.
		v, err := fetch(context.WithoutCancel(ctx), server)
		if err != nil {
			slog.Error("lastintel fetch failed", "server", server, "error", err)
		} else {
			c.value, c.fetched = v, now
		}
	}
	return c.value, c.fetched
}

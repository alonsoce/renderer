package metrics

import (
	"fmt"
	"io"
	"sync/atomic"
	"time"
)

type Collector struct {
	renderSuccess atomic.Uint64
	renderError   atomic.Uint64
	activeRenders atomic.Int64
	totalDuration atomic.Int64
}

func NewCollector() *Collector {
	return &Collector{}
}

func (c *Collector) StartRender() {
	c.activeRenders.Add(1)
}

func (c *Collector) ObserveRender(duration time.Duration, err error) {
	c.activeRenders.Add(-1)
	c.totalDuration.Add(duration.Milliseconds())
	if err != nil {
		c.renderError.Add(1)
		return
	}
	c.renderSuccess.Add(1)
}

func (c *Collector) WritePrometheus(w io.Writer) {
	success := c.renderSuccess.Load()
	errors := c.renderError.Load()
	active := c.activeRenders.Load()
	totalMs := c.totalDuration.Load()
	total := int64(success + errors)
	avgMs := int64(0)
	if total > 0 {
		avgMs = totalMs / total
	}

	fmt.Fprintf(w, "render_success_total %d\n", success)
	fmt.Fprintf(w, "render_error_total %d\n", errors)
	fmt.Fprintf(w, "active_renders %d\n", active)
	fmt.Fprintf(w, "render_avg_duration_ms %d\n", avgMs)
}

package main

import (
	"context"
	"time"
)

type AnalyticsEvent struct {
	Route string
	Status int
	Duration time.Duration
}

type RouteStats struct {
	Requests int // total requests received
	Status2xx int // total success responses
	Status4xx int // total client error responses
	Status5xx int // total server error responses
	TotalDuration time.Duration // total duration of all requests
}

type AnalyticsCollector struct {
	events chan AnalyticsEvent
	stats map[string]*RouteStats
}

func NewAnalyticsCollector(bufferSize int) *AnalyticsCollector {
	return &AnalyticsCollector{
		events: make(chan AnalyticsEvent, bufferSize),
		stats: make(map[string]*RouteStats),
	}
}

func (c *AnalyticsCollector) Record(ev AnalyticsEvent) {
	c.events <- ev
}

func (c *AnalyticsCollector) Run(ctx context.Context) {
	for {
		select {
		case <- ctx.Done():
			// drain remaining buffered events before exiting
			for {
				select {
				case ev := <- c.events:
					c.apply(ev)
				default:
					return
				}
			}
		case ev := <- c.events:
			c.apply(ev)
		}
	}
}

func (c *AnalyticsCollector) apply(ev AnalyticsEvent) {
	s, ok := c.stats[ev.Route]
	if !ok {
		s = &RouteStats{}
		c.stats[ev.Route] = s
	}
	s.Requests++
	s.TotalDuration += ev.Duration

	switch {
	case ev.Status >= 500:
		s.Status5xx++
	case ev.Status >= 400:
		s.Status4xx++
	case ev.Status >= 200 && ev.Status < 300:
		s.Status2xx++
	}

}
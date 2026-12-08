package main

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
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
	totalRequests int
	totalDuration time.Duration
	events chan AnalyticsEvent
	snapReq chan chan AnalyticsSnapshot
	stats map[string]*RouteStats
}

func NewAnalyticsCollector(bufferSize int) *AnalyticsCollector {
	return &AnalyticsCollector{
		events: make(chan AnalyticsEvent, bufferSize),
		snapReq: make(chan chan AnalyticsSnapshot),
		stats: make(map[string]*RouteStats),
	}
}

func (c *AnalyticsCollector) Record(ev AnalyticsEvent) {
	c.events <- ev
}

func (c *AnalyticsCollector) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			close(c.events)
			for ev := range c.events {
				c.apply(ev)
			}
			return
		case respCh := <-c.snapReq:
			respCh <- c.buildSnapshot()
		case ev := <-c.events:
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

	c.totalRequests++
	c.totalDuration += ev.Duration
}

func (c *AnalyticsCollector) buildSnapshot() AnalyticsSnapshot {
	routes := make(map[string]RouteStats, len(c.stats))
	for k, v := range c.stats {
		if v != nil {
			routes[k] = *v
		}
	}
	return AnalyticsSnapshot{
		TotalRequests: c.totalRequests,
		TotalDuration: c.totalDuration,
		Routes:        routes,
	}
}

type AnalyticsSnapshot struct {
	TotalRequests int
	TotalDuration time.Duration
	Routes map[string]RouteStats
}

func (c *AnalyticsCollector) Snapshot() AnalyticsSnapshot {
	respCh := make(chan AnalyticsSnapshot, 1)
	c.snapReq <- respCh
	return <- respCh
}


type routeData struct {
	Prefix string `json:"prefix"`
	// Target string `json:"target_url"`
	Requests int `json:"requests"`
	TotalDuration int64 `json:"total_duration_ms"`
	AvgDuration float32 `json:"average_duration_ms"`
	Status2xx int `json:"status_2xx"`
	Status4xx int `json:"status_4xx"`
	Status5xx int `json:"status_5xx"`
}
type analyticsResponse struct {
	Requests int `json:"requests"`
	TotalDuration int64 `json:"total_duration_ms"`
	AvgDuration float32 `json:"average_duration_ms"`
	RouteStats []routeData `json:"route_stats"`
}
// Returns current state of analytics collector
func (c *AnalyticsCollector) getAnalytics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	route_stats := []routeData{}

	snap := c.Snapshot()

	for k, v := range snap.Routes {
		a := float64(0)
		if v.Requests > 0 {
			a = float64(v.TotalDuration.Milliseconds()) / float64(v.Requests)
		}
		ar := float32(math.Round(a*100) / 100)
		r := routeData{
			Prefix: k,
			// Target: ,
			Requests: v.Requests,
			TotalDuration: v.TotalDuration.Milliseconds(),
			AvgDuration: ar,
			Status2xx: v.Status2xx,
			Status4xx: v.Status4xx,
			Status5xx: v.Status5xx,
		}

		route_stats = append(route_stats, r)
	}
	a := float64(0)
	if snap.TotalRequests > 0 {
		a = float64(snap.TotalDuration.Milliseconds()) / float64(snap.TotalRequests)
	}
	ar := float32(math.Round(a*100) / 100)	

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.Encode(analyticsResponse{
		Requests: snap.TotalRequests,
		TotalDuration: snap.TotalDuration.Milliseconds(),
		AvgDuration: ar,
		RouteStats: route_stats,
	})
}
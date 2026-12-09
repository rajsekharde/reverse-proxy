package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"sync"
	"time"
)

type TargetStatus struct {
	StatusConnected string
	StatusDisconnected string
	status map[string]string
	pr *ProxyRouter
	mu sync.RWMutex
}

func NewTargetStatus(pr *ProxyRouter) *TargetStatus {
	ts := &TargetStatus{
		StatusConnected: "CONNECTED",
		StatusDisconnected: "DISCONNECTED",
		status: make(map[string]string),
		pr: pr,
	}

	for _, rt := range pr.Routes {
		for _, t := range rt.Targets {
			if pr.isReachable(t.URL.Host) {
				ts.status[t.URL.Host] = ts.StatusConnected
			} else {
				ts.status[t.URL.Host] = ts.StatusDisconnected
			}
		}
	}

	return ts
}

func (tst *TargetStatus) UpdateStatus() {
	tst.mu.Lock()
	defer tst.mu.Unlock()

	for host := range tst.status {
		if tst.pr.isReachable(host) {
			tst.status[host] = tst.StatusConnected
		} else {
			tst.status[host] = tst.StatusDisconnected
		}
	}
}

func (tst *TargetStatus) GetStatus(host string) (string, bool) {
	tst.mu.RLock()
	defer tst.mu.RUnlock()

	st, ok := tst.status[host]
	if !ok {
		return "", false
	}
	return st, true
}


type AnalyticsEvent struct {
	Prefix string
	TargetHost string
	Status int
	Duration time.Duration
}

type TargetStats struct {
	Requests int
	Status string
	Status2xx int
	Status3xx int
	Status4xx int
	Status5xx int
	TotalDuration time.Duration
}

type RouteStats struct {
	Requests int // total requests received
	Status2xx int // total success responses
	Status3xx int // total redirect responses
	Status4xx int // total client error responses
	Status5xx int // total server error responses
	TotalDuration time.Duration // total duration of all requests
	TargetStats map[string]*TargetStats // maps host to stats
}

type AnalyticsCollector struct {
	totalRequests int
	totalDuration time.Duration
	events chan AnalyticsEvent
	snapReq chan chan AnalyticsSnapshot
	stats map[string]*RouteStats
	prefixH *PrefixHandler
	tst *TargetStatus
}

func NewAnalyticsCollector(bufferSize int, pr *ProxyRouter, tst *TargetStatus) *AnalyticsCollector {
	statsMap := make(map[string]*RouteStats)

	for _, rt := range pr.Routes {
		rs := &RouteStats{}

		tss := map[string]*TargetStats{}
		for _, t := range rt.Targets {
			st, ok := tst.GetStatus(t.URL.Host)
			if !ok {
				st = "INVALID"
			}
			tss[t.URL.Host] = &TargetStats{
				Status: st,
			}
		}

		rs.TargetStats = tss

		statsMap[rt.Prefix] = rs
	}

	return &AnalyticsCollector{
		events: make(chan AnalyticsEvent, bufferSize),
		snapReq: make(chan chan AnalyticsSnapshot),
		stats: statsMap,
		prefixH: NewPrefixHandler(),
		tst: tst,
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
	s, ok := c.stats[ev.Prefix]
	if !ok {
		s = &RouteStats{}
		c.stats[ev.Prefix] = s
	}
	s.Requests++
	s.TotalDuration += ev.Duration

	ts, ok := s.TargetStats[ev.TargetHost]
	if !ok {
		ts = &TargetStats{}
		s.TargetStats[ev.TargetHost] = ts
	}
	ts.Requests++
	ts.TotalDuration += ev.Duration

	switch {
	case ev.Status >= 500:
		s.Status5xx++
		ts.Status5xx++
	case ev.Status >= 400:
		s.Status4xx++
		ts.Status4xx++
	case ev.Status >= 300:
		s.Status3xx++
		s.Status3xx++
	case ev.Status >= 200:
		s.Status2xx++
		s.Status2xx++
	}

	c.totalRequests++
	c.totalDuration += ev.Duration
}

func (c *AnalyticsCollector) buildSnapshot() AnalyticsSnapshot {
	routes := make(map[string]*RouteStats, len(c.stats))
	for k, v := range c.stats {
		if v != nil {
			routes[k] = v
		}

		ts := make(map[string]*TargetStats)
		for k2, v2 := range v.TargetStats {
			if v2 != nil {
				ts[k2] = v2
			}
		}
		v.TargetStats = ts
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
	Routes map[string]*RouteStats
}

func (c *AnalyticsCollector) Snapshot() AnalyticsSnapshot {
	respCh := make(chan AnalyticsSnapshot, 1)
	c.snapReq <- respCh
	return <- respCh
}


type targetData struct {
	Host string `json:"host"`
	Status string `json:"status"`
	Requests int `json:"requests"`
	TotalDuration int64 `json:"total_duration_ms"`
	AvgDuration float32 `json:"average_duration_ms"`
	Status2xx int `json:"status_2xx"`
	Status3xx int `json:"status_3xx"`
	Status4xx int `json:"status_4xx"`
	Status5xx int `json:"status_5xx"`
}
type routeData struct {
	Prefix string `json:"prefix"`
	Requests int `json:"requests"`
	TotalDuration int64 `json:"total_duration_ms"`
	AvgDuration float32 `json:"average_duration_ms"`
	Status2xx int `json:"status_2xx"`
	Status3xx int `json:"status_3xx"`
	Status4xx int `json:"status_4xx"`
	Status5xx int `json:"status_5xx"`
	TargetStats []targetData `json:"target_stats"`
}
type analyticsResponse struct {
	Timestamp time.Time `json:"timestamp"`
	Requests int `json:"requests"`
	TotalDuration int64 `json:"total_duration_ms"`
	AvgDuration float32 `json:"average_duration_ms"`
	RouteStats []routeData `json:"route_stats"`
}

func (c *AnalyticsCollector) buildPayload(s *AnalyticsSnapshot) *analyticsResponse {
	route_stats := []routeData{}

	for k, v := range s.Routes {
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
			Status3xx: v.Status3xx,
			Status4xx: v.Status4xx,
			Status5xx: v.Status5xx,
		}

		ts := []targetData{}
		for k2, v2 := range v.TargetStats {
			a := float64(0)
			if v2.Requests > 0 {
				a = float64(v2.TotalDuration.Milliseconds()) / float64(v2.Requests)
			}
			ar := float32(math.Round(a*100) / 100)

			st, ok := c.tst.GetStatus(k2)
			if !ok {
				st = "INVALID"
			}
			t := targetData{
				Host: k2,
				Status: st,
				Requests: v2.Requests,
				TotalDuration: v2.TotalDuration.Milliseconds(),
				AvgDuration: ar,
				Status2xx: v2.Status2xx,
				Status3xx: v2.Status3xx,
				Status4xx: v2.Status4xx,
				Status5xx: v2.Status5xx,
			}
			ts = append(ts, t)
		}
		r.TargetStats = ts

		route_stats = append(route_stats, r)
	}
	a := float64(0)
	if s.TotalRequests > 0 {
		a = float64(s.TotalDuration.Milliseconds()) / float64(s.TotalRequests)
	}
	ar := float32(math.Round(a*100) / 100)

	return &analyticsResponse{
		Requests: s.TotalRequests,
		TotalDuration: s.TotalDuration.Milliseconds(),
		AvgDuration: ar,
		RouteStats: route_stats,
	}
}

// Returns a snapshot of analytics collector
func (c *AnalyticsCollector) getAnalytics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	snap := c.Snapshot()
	resp := c.buildPayload(&snap)
	resp.Timestamp = time.Now()

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.Encode(*resp)
}

// streams analytics snapshots over SSE
func (c *AnalyticsCollector) getAnalyticsSSE(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	log.Println(c.prefixH.Admin("Stream client connected"))

	rc := http.NewResponseController(w)

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <- r.Context().Done():
			log.Println(c.prefixH.Admin("Stream client disconnected"))
			return
		case t := <- ticker.C:
			snap := c.Snapshot()
			body := c.buildPayload(&snap)
			body.Timestamp = t.UTC()

			rawJSON, err := json.Marshal(body)
			if err != nil {
				msg := fmt.Sprintf("marshal error: %v", err)
				log.Println(c.prefixH.AdminError(msg))
				return
			}

			// SSE frames end with a blank line (\n\n).
			if _, err := fmt.Fprintf(w, "event: metric\ndata: %s\n\n", rawJSON); err != nil {
				msg := fmt.Sprintf("write error: %v", err)
				log.Println(c.prefixH.AdminError(msg))
				return
			}

			if err := rc.Flush(); err != nil {
				msg := fmt.Sprintf("flush error: %v", err)
				log.Println(c.prefixH.AdminError(msg))
				return
			}
		}
	}
}

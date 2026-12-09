package main

import (
	"context"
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

func (tst *TargetStatus) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			tst.UpdateStatus()
		}
	}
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
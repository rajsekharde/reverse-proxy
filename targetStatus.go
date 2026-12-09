package main

import (
	"context"
	"net"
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
			host := t.URL.Host
			conn , err := net.DialTimeout("tcp", host, 1 * time.Second)
			if err != nil {
				ts.status[host] = ts.StatusDisconnected
				continue
			}
			_ = conn.Close()
			ts.status[host] = ts.StatusConnected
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
	tst.mu.RLock()
	hosts := make([]string, 0, len(tst.status))
	for host := range tst.status {
		hosts = append(hosts, host)
	}
	tst.mu.RUnlock()

	results := make(map[string]string, len(hosts))
	for _, host := range hosts {
		conn , err := net.DialTimeout("tcp", host, 1 * time.Second)
		if err != nil {
			results[host] = tst.StatusDisconnected
			continue
		}
		_ = conn.Close()
		results[host] = tst.StatusConnected
	}

	tst.mu.Lock()
	for host, st := range results {
		_, exists := tst.status[host]
		if exists {
			tst.status[host] = st
		}
	}
	tst.mu.Unlock()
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
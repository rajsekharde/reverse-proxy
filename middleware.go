package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"time"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// for implementing http.Flusher for SSE endpoint
func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

func (r *statusRecorder) Flush() {
	if flusher, ok := r.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

// Logging & Analytics Middleware: logs requests and records analytics
func LAMiddleware(next http.Handler, h *PrefixHandler, isProxy bool, c *AnalyticsCollector, cfg *Config) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{
			ResponseWriter: w,
			status:         http.StatusOK,
		}

		next.ServeHTTP(rec, r)

		targetHost := rec.Header().Get("X-Upstream-Host")
		rec.Header().Del("X-Upstream-Host")

		baseMsg := fmt.Sprintf("%s %s : %d (%s)",
			r.Method,
			r.URL.RequestURI(),
			rec.status,
			time.Since(start),
		)

		var finalMsg string
		if(isProxy) {
			finalMsg = h.Proxy(baseMsg)
		} else {
			finalMsg = h.Admin(baseMsg)
		}

		log.Println(finalMsg)

		_, port, _ := net.SplitHostPort(r.Host)
		// log.Printf("Port: %v\n", port)
		port = ":" + port;

		// skip analytics collection if it's an admin request
		if port == cfg.AdminServer.Port {
			return
		}

		prefix := "unknown"
		for _, rt := range cfg.Routes {
			if strings.HasPrefix(r.URL.Path, rt.Prefix) {
				prefix = rt.Prefix
			}
		}

		// scheme := "http"
    	// if r.TLS != nil {
        // 	scheme = "https"
    	// }
    	// targetURL := fmt.Sprintf("%s://%s", scheme, r.Host)

		// record analytics
		ev := AnalyticsEvent{
			Prefix: prefix,
			TargetHost: targetHost,
			Status: rec.status,
			Duration: time.Since(start),
		}

		// send event to collector
		c.Record(ev)
	})
}
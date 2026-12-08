package main

import (
	"fmt"
	"log"
	"net/http"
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

func loggingMiddleware(next http.Handler, h *PrefixHandler, isProxy bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{
			ResponseWriter: w,
			status:         http.StatusOK,
		}

		next.ServeHTTP(rec, r)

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
	})
}

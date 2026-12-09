package main

import (
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

type Target struct {
	URL *url.URL
}

type Route struct {
	Prefix string
	Targets []*Target
}

type ProxyRouter struct {
	Routes []Route
	Client *http.Client
}

// Parses raw URLs from cfg into url.URL, creates new ProxyRouter 
func NewRouter(cfg *Config) (*ProxyRouter, error) {
	var routes []Route
	for _, rt := range cfg.Routes {
		targets := []*Target{}

		for _, tr := range rt.Targets {
			parsedURL, err := url.Parse(tr.URL)
			if err != nil {
				return nil, err
			}
			t := &Target{
				URL: parsedURL,
			}

			targets = append(targets, t)
		}

		newRoute := Route{
			Prefix: rt.Prefix,
			Targets: targets,
		}

		routes = append(routes, newRoute)
	}

	// sort routes by length to match longest prefix first
	sort.SliceStable(routes, func(i, j int) bool {
		return len(routes[i].Prefix) > len(routes[j].Prefix)
	})

	return &ProxyRouter{
		Routes: routes,
		Client: &http.Client{
			Timeout: 30 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse // Let client handle redirects
			},
		},
	}, nil
}

// Returns true if path matches any available route prefix
func (p *ProxyRouter) match(path string) (Route, bool) {
	for _, rt := range p.Routes {
		if strings.HasPrefix(path, rt.Prefix) {
			return rt, true
		}
	}
	return Route{}, false
}

// Matches prefix with available routes, creates new HTTP client
// and forwards request to upstream route
func (p *ProxyRouter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// find matching route
	route, ok := p.match(r.URL.Path)
	if !ok {
		http.Error(w, "No matching route", http.StatusNotFound)
		return
	}

	// prepare outgoing URL
	outURL := *route.Targets[0].URL
	outURL.Path = r.URL.Path
	outURL.RawQuery = r.URL.RawQuery

	// create new http request
	outReq, err := http.NewRequestWithContext(
		r.Context(),
		r.Method,
		outURL.String(),
		r.Body,
	)
	if err != nil {
		http.Error(w, "Failed to build upstream request", http.StatusInternalServerError)
		return
	}
	outReq.Header = r.Header.Clone()
	outReq.Host = route.Targets[0].URL.Host

	// Set X-Forwarded-For / X-Forwarded-Host appropriately here
	// write the target url in response header
	w.Header().Set("X-Upstream-Host", outReq.Host)

	// execute the request
	resp, err := p.Client.Do(outReq)
	if err != nil {
		http.Error(w, "Upstream unavailable", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// copy response
	copyHeader(w.Header(), resp.Header)

	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}

func copyHeader(dst, src http.Header) {
	for k, vv := range src {
		for _, v := range vv {
			dst.Add(k, v)
		}
	}
}

func (p *ProxyRouter) isReachable(url *url.URL) bool {
	conn , err := net.DialTimeout("tcp", url.Host, 1 * time.Second)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}
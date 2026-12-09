package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	prefixH := NewPrefixHandler()

	// load config file
	cfg, err := LoadConfig("proxy-config.yml")
	if err != nil {
		msg := fmt.Sprintf("Failed to load config file: %v", err)
		log.Println(prefixH.Error(msg))
		os.Exit(1)
	}
	log.Println(prefixH.Info("Config file loaded"))


	// create proxy router and server
	router, err := NewRouter(cfg)
	if err != nil {
		msg := fmt.Sprintf("Failed to create router: %v", err)
		log.Println(prefixH.Error(msg))
		os.Exit(1)
	}
	log.Println(prefixH.Info("Router created"))

	// create analytics collector and target status recorder
	tst := NewTargetStatus(router)
	ac := NewAnalyticsCollector(1024, router, tst)

	proxyMux := http.NewServeMux()

	// register proxy endpoints
	proxyMux.Handle("/", router)

	proxyServer := &http.Server{
		Addr:    cfg.ProxyServer.Port,
		Handler: LAMiddleware(proxyMux, prefixH, true, ac, cfg),
	}


	// create admin router and server
	adminMux := http.NewServeMux()

	// register admin endpoints
	fs := http.FileServer(http.Dir("./dashboard"))
	adminMux.Handle("GET /", fs)
	adminMux.HandleFunc("GET /health", getHealth)
	adminMux.HandleFunc("GET /analytics/snapshot", ac.getAnalytics)
	adminMux.HandleFunc("GET /analytics/stream", ac.getAnalyticsSSE)

	adminServer := &http.Server{
		Addr:    cfg.AdminServer.Port,
		Handler: LAMiddleware(adminMux, prefixH, false, ac, cfg),
	}


	// run analytics collector and target status recorder in separate goroutines
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var wg sync.WaitGroup
	wg.Go(func() {
		log.Println(prefixH.Info("Analytics collector started"))
		ac.Run(ctx)
		log.Println(prefixH.Info("Analytics collector stopped"))
	})
	wg.Go(func() {
		log.Println(prefixH.Info("Target status recorder started"))
		tst.Run(ctx, 5 * time.Second)
		log.Println(prefixH.Info("Target status recorder stopped"))
	})


	// run proxy and admin servers in separate goroutines

	// buffered channel for catching errors
	errChan := make(chan error, 2)

	// proxy server
	go func() {
		log.Println(prefixH.Info("Proxy server listening on:"), proxyServer.Addr)
		err := proxyServer.ListenAndServe()
		if err != nil {
			errChan <- fmt.Errorf("Proxy server: %w", err)
		}
	}()

	// admin server
	go func() {
		log.Println(prefixH.Info("Admin server listening on:"), adminServer.Addr)
		err := adminServer.ListenAndServe()
		if err != nil {
			errChan <- fmt.Errorf("Admin server: %w", err)
		}
	}()


	// catch errors pushed to channel and print them
	select {
	case <-ctx.Done():
		fmt.Println()
		log.Println(prefixH.Info("Shutdown signal received"))

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := proxyServer.Shutdown(shutdownCtx); err != nil {
			log.Println(prefixH.Error(fmt.Sprintf("Proxy server shutdown: %v", err)))
		}
		log.Println(prefixH.Info("Proxy server stopped"))
		if err := adminServer.Shutdown(shutdownCtx); err != nil {
			log.Println(prefixH.Error(fmt.Sprintf("Admin server shutdown: %v", err)))
		}
		log.Println(prefixH.Info("Admin server stopped"))

	case err := <-errChan:
		log.Println(prefixH.Error(err.Error()))

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		_ = proxyServer.Shutdown(shutdownCtx)
		_ = adminServer.Shutdown(shutdownCtx)
		stop()
	}

	wg.Wait()
	log.Println(prefixH.Info("Shutdown complete"))
}

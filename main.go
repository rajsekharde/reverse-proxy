package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	prefixH := NewPrefixHandler()
	ac := NewAnalyticsCollector(10)
	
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

	proxyMux := http.NewServeMux()
	
	// register proxy endpoints
	proxyMux.Handle("/", router)
	
	proxyServer := &http.Server{
		Addr:    cfg.ProxyServer.Port,
		Handler: LAMiddleware(proxyMux, prefixH, true, ac),
	}


	// create admin router and server
	adminMux := http.NewServeMux()

	// register admin endpoints
	adminMux.HandleFunc("GET /health", getHealth)
	
	adminServer := &http.Server{
		Addr:    cfg.AdminServer.Port,
		Handler: LAMiddleware(adminMux, prefixH, false, ac),
	}

	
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
	err = <- errChan
	log.Println(prefixH.Error(err.Error()))
}

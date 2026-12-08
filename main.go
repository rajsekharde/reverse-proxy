package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	// load config file
	cfg, err := LoadConfig("proxy-config.yml")
	if err != nil {
		log.Printf("Failed to load config file: %v\n", err)
		os.Exit(1)
	}
	log.Println("Config file loaded")


	// create proxy router and server
	router, err := NewRouter(cfg)
	if err != nil {
		log.Printf("Failed to create router: %v\n", err)
		os.Exit(1)
	}
	log.Println("Router created")

	proxyMux := http.NewServeMux()
	
	// register proxy endpoints
	proxyMux.Handle("/", router)
	
	proxyServer := &http.Server{
		Addr:    cfg.ProxyServer.Port,
		Handler: loggingMiddleware(proxyMux),
	}


	// create admin router and server
	adminMux := http.NewServeMux()

	// register admin endpoints
	adminMux.HandleFunc("GET /health", getHealth)
	
	adminServer := &http.Server{
		Addr:    cfg.AdminServer.Port,
		Handler: loggingMiddleware(adminMux),
	}

	// buffered channel for catching errors
	errChan := make(chan error, 2)
	
	// run proxy and admin servers in separate goroutines 
	
	// proxy server
	go func() {
		log.Println("Proxy server listening on: ", proxyServer.Addr)
		err = proxyServer.ListenAndServe()
		if err != nil {
			errChan <- fmt.Errorf("Proxy server: %w", err)
		}
	}()
	
	// admin server
	go func() {
		log.Println("Admin server listening on: ", adminServer.Addr)
		err = adminServer.ListenAndServe()
		if err != nil {
			errChan <- fmt.Errorf("Admin server: %w", err)
		}
	}()

	// catch errors pushed to channel and print them
	err = <- errChan
	log.Printf("Server error: %v\n", err)
}

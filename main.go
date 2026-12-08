package main

import (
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

	router, err := NewRouter(cfg)
	if err != nil {
		log.Printf("Failed to create router: %v\n", err)
		os.Exit(1)
	}
	log.Println("Router created")

	mux := http.NewServeMux()

	// register proxy's own endpoints. takes priority over downstream routes
	mux.HandleFunc("GET /health", getHealth)

	// forward remaining endpoints to router
	mux.Handle("/", router)

	server := &http.Server{
		Addr: ":8080",
		Handler: loggingMiddleware(mux),
	}

	log.Println("Reverse Proxy listening on: 8080")
	err = server.ListenAndServe()
	if err != nil {
		log.Printf("Failed to start HTTP server, error: %v\n", err)
	}
}
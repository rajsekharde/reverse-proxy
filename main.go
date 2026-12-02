package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	// load config file
	_, err := LoadConfig("proxy-config.yml")
	if err != nil {
		log.Printf("Failed to load config file: %v\n", err)
		os.Exit(1)
	}
	log.Println("Loaded config file")

	mux := http.NewServeMux()

	// register handlers
	mux.HandleFunc("GET /health", getHealth)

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
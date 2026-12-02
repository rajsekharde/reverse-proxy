package main

import (
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", getHealth)

	server := &http.Server{
		Addr: ":8080",
		Handler: loggingMiddleware(mux),
	}

	log.Println("Reverse Proxy listening on: 8080")
	err := server.ListenAndServe()
	if err != nil {
		log.Printf("Failed to start HTTP server, error: %v\n", err)
	}
}
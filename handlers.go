package main

import (
	"encoding/json"
	"net/http"
)

// Returns running status of server
func getHealth(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "running",
	})
}

package httpserver

import (
	"encoding/json"
	"log"
	"net/http"
)

func registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/health/live", healthHandler)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content type", "application/json")

	response := map[string]string{
		"status":  "ok",
		"service": "EMIS backend",
		"vercion": "1.0.0",
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("failed to encode response: %v", err)
	}
}

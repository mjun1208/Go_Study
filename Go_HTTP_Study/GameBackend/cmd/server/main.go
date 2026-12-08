package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	// Reseponseをjson形式に
	w.Header().Set("Content-Type", "application/json")

	err := json.NewEncoder(w).Encode(map[string]string{"status": "ok"})

	if err != nil {
		log.Println("JSON encode Error:", err)
	}
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", healthHandler)

	server := &http.Server{
		Addr:        "127.0.0.1:8080",
		Handler:     mux,
		ReadTimeout: 5 * time.Second,
	}

	log.Println("Game Backend Server Started!")

	err := server.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

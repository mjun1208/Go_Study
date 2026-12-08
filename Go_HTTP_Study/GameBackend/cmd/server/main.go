package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type GachaRatesResponse struct {
	// Struct Tag : Public変数をEncoding
	BannerID int            `json:"bannerId"`
	Rates    map[string]int `json:"rates"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	// Reseponseをjson形式に
	w.Header().Set("Content-Type", "application/json")

	err := json.NewEncoder(w).Encode(map[string]string{"status": "ok"})

	if err != nil {
		log.Println("JSON encode Error:", err)
	}
}

func gachaRatesHandler(w http.ResponseWriter, r *http.Request) {
	// Test Data
	response := GachaRatesResponse{
		BannerID: 1001,
		Rates: map[string]int{
			"SSR": 3,
			"SR":  17,
			"R":   80,
		},
	}

	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusOK)

	err := json.NewEncoder(w).Encode(response)

	if err != nil {
		log.Println("JSON Encode Error:", err)
	}
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", healthHandler)
	mux.HandleFunc("GET /api/v1/gacha/rates", gachaRatesHandler)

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

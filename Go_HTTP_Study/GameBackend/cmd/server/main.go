package main

import (
	"gamebackend/internal/handler"
	"log"
	"net/http"
	"time"
)

func newMux() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handler.Health)
	mux.HandleFunc("GET /api/v1/gacha/rates", handler.GachaRates)

	return mux
}

func main() {
	server := &http.Server{
		Addr:        "127.0.0.1:8080",
		Handler:     newMux(),
		ReadTimeout: 5 * time.Second,
	}

	log.Println("Game Backend Server Started!")

	err := server.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

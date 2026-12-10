package handler

import (
	"encoding/json"
	"log"
	"net/http"
)

// GET /healthz
func Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	err := json.NewEncoder(w).Encode(
		map[string]string{
			"status": "ok",
		},
	)

	if err != nil {
		log.Println("Health JSON Error:", err)
	}
}

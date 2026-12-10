package handler

import (
	"encoding/json"
	"log"
	"net/http"
)

type GachaRatesResponse struct {
	BannerID int            `json:"bannerId"`
	Rates    map[string]int `json:"rates"`
}

// GET /api/v1/gacha/rates
func GachaRates(w http.ResponseWriter, r *http.Request) {
	response := GachaRatesResponse{
		BannerID: 1001,
		Rates: map[string]int{
			"SSR": 3,
			"SR":  17,
			"R":   80,
		},
	}

	w.Header().Set("Content-Type", "application/json")

	err := json.NewEncoder(w).Encode(response)

	if err != nil {
		log.Println("Gacha Rates JSON Error:", err)
	}
}

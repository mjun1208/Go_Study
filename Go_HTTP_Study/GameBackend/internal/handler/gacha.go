package handler

import (
	"encoding/json"
	"gamebackend/internal/service"
	"log"
	"net/http"
)

type GachaRatesResponse struct {
	BannerID int            `json:"bannerId"`
	Rates    map[string]int `json:"rates"`
}

// GET /api/v1/gacha/rates
func GachaRates(w http.ResponseWriter, r *http.Request) {
	result, err := service.GetGachaRates()

	if err != nil {
		log.Println("Gacha Service Error:", err)

		http.Error(
			w,
			"Internal Server Error",
			http.StatusInternalServerError,
		)
		return
	}

	response := GachaRatesResponse{
		BannerID: result.BannerID,
		Rates:    result.Rates,
	}

	w.Header().Set("Content-Type", "application/json")

	err = json.NewEncoder(w).Encode(response)

	if err != nil {
		log.Println("Gacha Rates JSON Error:", err)
	}
}

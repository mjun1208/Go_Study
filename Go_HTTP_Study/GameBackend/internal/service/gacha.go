package service

import "fmt"

type GachaRates struct {
	BannerID int            `json:"bannerId"`
	Rates    map[string]int `json:"rates"`
}

func GetGachaRates() (GachaRates, error) {
	rates := map[string]int{
		"SSR": 3,
		"SR":  17,
		"R":   80,
	}

	total := 0

	for _, rate := range rates {
		total += rate
	}

	if total != 100 {
		return GachaRates{},
			fmt.Errorf("invalid rate total: %d", total)
	}

	return GachaRates{
		BannerID: 1001,
		Rates:    rates,
	}, nil
}

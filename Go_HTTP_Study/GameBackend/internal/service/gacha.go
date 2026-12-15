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

	if err := validateGachaRates(rates); err != nil {
		return GachaRates{}, err
	}

	return GachaRates{
		BannerID: 1001,
		Rates:    rates,
	}, nil
}

func validateGachaRates(rates map[string]int) error {
	total := 0

	for rarity, rate := range rates {
		if rate < 0 {
			return fmt.Errorf("negative rate: %s = %d", rarity, rate)
		}

		total += rate
	}

	if total != 100 {
		return fmt.Errorf("invalid rate total: %d", total)
	}

	return nil
}

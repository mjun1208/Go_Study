package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGachaRates(t *testing.T) {
	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/gacha/rates",
		nil,
	)

	// HTTPレスポンスを記録
	recorder := httptest.NewRecorder()

	// Handler実行
	GachaRates(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("Expected Status=200, Got=%d", recorder.Code)
	}

	var result GachaRatesResponse

	err := json.NewDecoder(recorder.Body).Decode(&result)

	if err != nil {
		t.Fatalf("JSON Decode Error: %v", err)
	}

	expectedRates := map[string]int{
		"SSR": 3,
		"SR":  17,
		"R":   80,
	}

	for rarity, expected := range expectedRates {
		actual := result.Rates[rarity]

		if actual != expected {
			t.Errorf("%s: Expected=%d, Got=%d", rarity, expected, actual)
		}
	}
}

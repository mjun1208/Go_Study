package handler

import (
	"encoding/json"
	"errors"
	"gamebackend/internal/service"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGachaRatesServiceError(t *testing.T) {
	fakeService := func() (service.GachaRates, error) {
		return service.GachaRates{}, errors.New("database connection failed")
	}

	testHandler := makeGachaRatesHandler(fakeService)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/gacha/rates",
		nil,
	)

	recorder := httptest.NewRecorder()

	testHandler(recorder, req)

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("Expected Status=500, Got=%d", recorder.Code)
	}

	if strings.Contains(recorder.Body.String(), "database connection failed") {
		t.Error("Internal Error Details Leaked")
	}
}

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

package service

import "testing"

func TestGetGachaRates(t *testing.T) {
	result, err := GetGachaRates()

	if err != nil {
		t.Fatalf("Unexpected Error: %v", err)
	}

	total := 0

	for _, rate := range result.Rates {
		total += rate
	}

	if total != 100 {
		t.Errorf(
			"Expected Total=100, Got=%d",
			total,
		)
	}
}

func TestValidateGachaRates(t *testing.T) {
	// Table Driven Test
	tests := []struct {
		name    string
		rates   map[string]int
		wantErr bool
	}{
		{
			name: "Valid Rates",
			rates: map[string]int{
				"SSR": 3, "SR": 17, "R": 80,
			},
			wantErr: false,
		},
		{
			name: "Total Exceeds 100",
			rates: map[string]int{
				"SSR": 4, "SR": 17, "R": 80,
			},
			wantErr: true,
		},
		{
			name: "Negative Rate",
			rates: map[string]int{
				"SSR": -1, "SR": 21, "R": 80,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateGachaRates(tt.rates)

			if (err != nil) != tt.wantErr {
				t.Errorf(
					"Expected Error=%v, Got=%v",
					tt.wantErr,
					err,
				)
			}
		})
	}
}

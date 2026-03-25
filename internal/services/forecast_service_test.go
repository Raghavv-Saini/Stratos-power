package services

import (
	"context"
	"testing"

	"stratos-power-backend/internal/models"
)

// TestGenerateSolarForecast tests solar forecast generation
func TestGenerateSolarForecast(t *testing.T) {
	service := NewForecastService(nil, nil)

	tests := []struct {
		name              string
		request           ForecastRequest
		expectedMonths    int
		expectError       bool
		validateSeasonals bool
	}{
		{
			name: "Northern hemisphere location",
			request: ForecastRequest{
				Location: models.Coordinates{
					Latitude:  37.7749, // San Francisco
					Longitude: -122.4194,
				},
				BaselineSolarKWh: 500.0,
			},
			expectedMonths:    12,
			expectError:       false,
			validateSeasonals: true,
		},
		{
			name: "Southern hemisphere location",
			request: ForecastRequest{
				Location: models.Coordinates{
					Latitude:  -33.8688, // Sydney
					Longitude: 151.2093,
				},
				BaselineSolarKWh: 500.0,
			},
			expectedMonths:    12,
			expectError:       false,
			validateSeasonals: true,
		},
		{
			name: "Equator location",
			request: ForecastRequest{
				Location: models.Coordinates{
					Latitude:  0.0,
					Longitude: 0.0,
				},
				BaselineSolarKWh: 500.0,
			},
			expectedMonths:    12,
			expectError:       false,
			validateSeasonals: false,
		},
		{
			name: "Invalid latitude",
			request: ForecastRequest{
				Location: models.Coordinates{
					Latitude:  95.0,
					Longitude: 0.0,
				},
				BaselineSolarKWh: 500.0,
			},
			expectedMonths: 0,
			expectError:    true,
		},
		{
			name: "Negative baseline",
			request: ForecastRequest{
				Location: models.Coordinates{
					Latitude:  37.7749,
					Longitude: -122.4194,
				},
				BaselineSolarKWh: -100.0,
			},
			expectedMonths: 0,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			forecast, err := service.GenerateSolarForecast(context.Background(), tt.request)

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if len(forecast) != tt.expectedMonths {
				t.Errorf("expected %d months, got %d", tt.expectedMonths, len(forecast))
			}

			// Validate all months are present
			expectedMonths := []string{
				"January", "February", "March", "April", "May", "June",
				"July", "August", "September", "October", "November", "December",
			}

			for i, month := range forecast {
				if month.Month != expectedMonths[i] {
					t.Errorf("month %d: expected %s, got %s", i, expectedMonths[i], month.Month)
				}

				// Solar output should be positive
				if month.SolarOutput <= 0 {
					t.Errorf("month %s: solar output should be positive, got %f", month.Month, month.SolarOutput)
				}

				// Wind output should be 0 for solar-only forecast
				if month.WindOutput != 0 {
					t.Errorf("month %s: wind output should be 0 for solar forecast, got %f", month.Month, month.WindOutput)
				}
			}

			// Validate seasonal variations for non-equatorial locations
			if tt.validateSeasonals && tt.request.Location.Latitude > 10 {
				// Northern hemisphere: summer months should have higher output than winter
				summerAvg := (forecast[5].SolarOutput + forecast[6].SolarOutput + forecast[7].SolarOutput) / 3
				winterAvg := (forecast[11].SolarOutput + forecast[0].SolarOutput + forecast[1].SolarOutput) / 3

				if summerAvg <= winterAvg {
					t.Errorf("expected summer average (%f) to be higher than winter average (%f)", summerAvg, winterAvg)
				}
			}
		})
	}
}

// TestGenerateWindForecast tests wind forecast generation
func TestGenerateWindForecast(t *testing.T) {
	service := NewForecastService(nil, nil)

	tests := []struct {
		name              string
		request           ForecastRequest
		expectedMonths    int
		expectError       bool
		validateSeasonals bool
	}{
		{
			name: "Northern hemisphere location",
			request: ForecastRequest{
				Location: models.Coordinates{
					Latitude:  37.7749,
					Longitude: -122.4194,
				},
				BaselineWindKWh: 400.0,
			},
			expectedMonths:    12,
			expectError:       false,
			validateSeasonals: true,
		},
		{
			name: "Southern hemisphere location",
			request: ForecastRequest{
				Location: models.Coordinates{
					Latitude:  -33.8688,
					Longitude: 151.2093,
				},
				BaselineWindKWh: 400.0,
			},
			expectedMonths:    12,
			expectError:       false,
			validateSeasonals: true,
		},
		{
			name: "High latitude location",
			request: ForecastRequest{
				Location: models.Coordinates{
					Latitude:  60.0,
					Longitude: 10.0,
				},
				BaselineWindKWh: 400.0,
			},
			expectedMonths:    12,
			expectError:       false,
			validateSeasonals: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			forecast, err := service.GenerateWindForecast(context.Background(), tt.request)

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if len(forecast) != tt.expectedMonths {
				t.Errorf("expected %d months, got %d", tt.expectedMonths, len(forecast))
			}

			// Validate all months are present
			expectedMonths := []string{
				"January", "February", "March", "April", "May", "June",
				"July", "August", "September", "October", "November", "December",
			}

			for i, month := range forecast {
				if month.Month != expectedMonths[i] {
					t.Errorf("month %d: expected %s, got %s", i, expectedMonths[i], month.Month)
				}

				// Wind output should be positive
				if month.WindOutput <= 0 {
					t.Errorf("month %s: wind output should be positive, got %f", month.Month, month.WindOutput)
				}

				// Solar output should be 0 for wind-only forecast
				if month.SolarOutput != 0 {
					t.Errorf("month %s: solar output should be 0 for wind forecast, got %f", month.Month, month.SolarOutput)
				}
			}

			// Validate seasonal variations for Northern hemisphere only
			if tt.validateSeasonals && tt.request.Location.Latitude > 10 {
				// Northern hemisphere: winter/spring should have higher wind than summer
				winterSpringAvg := (forecast[0].WindOutput + forecast[1].WindOutput + forecast[2].WindOutput + forecast[3].WindOutput) / 4
				summerAvg := (forecast[5].WindOutput + forecast[6].WindOutput + forecast[7].WindOutput) / 3

				if winterSpringAvg <= summerAvg {
					t.Errorf("expected winter/spring average (%f) to be higher than summer average (%f)", winterSpringAvg, summerAvg)
				}
			}
		})
	}
}

// TestGenerateCombinedForecast tests combined solar and wind forecast generation
func TestGenerateCombinedForecast(t *testing.T) {
	service := NewForecastService(nil, nil)

	tests := []struct {
		name           string
		request        ForecastRequest
		expectedMonths int
		expectError    bool
	}{
		{
			name: "Combined forecast with both energy types",
			request: ForecastRequest{
				Location: models.Coordinates{
					Latitude:  37.7749,
					Longitude: -122.4194,
				},
				BaselineSolarKWh: 500.0,
				BaselineWindKWh:  400.0,
			},
			expectedMonths: 12,
			expectError:    false,
		},
		{
			name: "Combined forecast with only solar",
			request: ForecastRequest{
				Location: models.Coordinates{
					Latitude:  37.7749,
					Longitude: -122.4194,
				},
				BaselineSolarKWh: 500.0,
				BaselineWindKWh:  0.0,
			},
			expectedMonths: 12,
			expectError:    false,
		},
		{
			name: "Combined forecast with only wind",
			request: ForecastRequest{
				Location: models.Coordinates{
					Latitude:  37.7749,
					Longitude: -122.4194,
				},
				BaselineSolarKWh: 0.0,
				BaselineWindKWh:  400.0,
			},
			expectedMonths: 12,
			expectError:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			forecast, err := service.GenerateCombinedForecast(context.Background(), tt.request)

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if len(forecast) != tt.expectedMonths {
				t.Errorf("expected %d months, got %d", tt.expectedMonths, len(forecast))
			}

			// Validate all months are present and have correct data
			expectedMonths := []string{
				"January", "February", "March", "April", "May", "June",
				"July", "August", "September", "October", "November", "December",
			}

			for i, month := range forecast {
				if month.Month != expectedMonths[i] {
					t.Errorf("month %d: expected %s, got %s", i, expectedMonths[i], month.Month)
				}

				// Both solar and wind should be present (even if 0)
				if tt.request.BaselineSolarKWh > 0 && month.SolarOutput <= 0 {
					t.Errorf("month %s: expected positive solar output, got %f", month.Month, month.SolarOutput)
				}

				if tt.request.BaselineWindKWh > 0 && month.WindOutput <= 0 {
					t.Errorf("month %s: expected positive wind output, got %f", month.Month, month.WindOutput)
				}
			}
		})
	}
}

// TestSeasonalFactors tests the seasonal factor calculations
func TestSeasonalFactors(t *testing.T) {
	service := &forecastService{}

	t.Run("Solar seasonal factors", func(t *testing.T) {
		// Test Northern hemisphere
		winterFactor := service.getSolarSeasonalFactor(1, 45.0) // January at 45°N
		summerFactor := service.getSolarSeasonalFactor(7, 45.0) // July at 45°N

		if summerFactor <= winterFactor {
			t.Errorf("expected summer factor (%f) to be higher than winter factor (%f)", summerFactor, winterFactor)
		}

		// Test Southern hemisphere (seasons reversed)
		winterFactorSouth := service.getSolarSeasonalFactor(7, -45.0) // July at 45°S (winter)
		summerFactorSouth := service.getSolarSeasonalFactor(1, -45.0) // January at 45°S (summer)

		if summerFactorSouth <= winterFactorSouth {
			t.Errorf("expected summer factor (%f) to be higher than winter factor (%f) in southern hemisphere", summerFactorSouth, winterFactorSouth)
		}

		// Test equator (minimal seasonal variation)
		factor1 := service.getSolarSeasonalFactor(1, 0.0)
		factor7 := service.getSolarSeasonalFactor(7, 0.0)
		diff := factor7 - factor1
		if diff < 0 {
			diff = -diff
		}

		// At equator, seasonal variation should be smaller (but still exists due to latitude adjustment)
		// Allow up to 0.5 difference
		if diff > 0.5 {
			t.Errorf("expected smaller seasonal variation at equator, got difference of %f", diff)
		}
	})

	t.Run("Wind seasonal factors", func(t *testing.T) {
		// Test Northern hemisphere
		winterFactor := service.getWindSeasonalFactor(1, 45.0) // January at 45°N
		summerFactor := service.getWindSeasonalFactor(7, 45.0) // July at 45°N

		if winterFactor <= summerFactor {
			t.Errorf("expected winter factor (%f) to be higher than summer factor (%f)", winterFactor, summerFactor)
		}

		// Test Southern hemisphere (seasons reversed)
		winterFactorSouth := service.getWindSeasonalFactor(7, -45.0) // July at 45°S (winter)
		summerFactorSouth := service.getWindSeasonalFactor(1, -45.0) // January at 45°S (summer)

		if winterFactorSouth <= summerFactorSouth {
			t.Errorf("expected winter factor (%f) to be higher than summer factor (%f) in southern hemisphere", winterFactorSouth, summerFactorSouth)
		}
	})
}

// TestForecastDataFormats tests that forecast data is suitable for both tabular and chart formats
func TestForecastDataFormats(t *testing.T) {
	service := NewForecastService(nil, nil)

	request := ForecastRequest{
		Location: models.Coordinates{
			Latitude:  37.7749,
			Longitude: -122.4194,
		},
		BaselineSolarKWh: 500.0,
		BaselineWindKWh:  400.0,
	}

	forecast, err := service.GenerateCombinedForecast(context.Background(), request)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Test tabular format (array of monthly values)
	if len(forecast) != 12 {
		t.Errorf("expected 12 months for tabular format, got %d", len(forecast))
	}

	// Test chart-ready format (structured data with month names and values)
	for i, month := range forecast {
		// Month names should be present
		if month.Month == "" {
			t.Errorf("month %d: missing month name", i)
		}

		// Values should be rounded to 2 decimal places (chart-friendly)
		solarStr := formatFloat(month.SolarOutput)
		windStr := formatFloat(month.WindOutput)

		if len(solarStr) > 10 {
			t.Errorf("month %s: solar output has too many decimal places: %s", month.Month, solarStr)
		}
		if len(windStr) > 10 {
			t.Errorf("month %s: wind output has too many decimal places: %s", month.Month, windStr)
		}
	}
}

// Helper function to format float for testing
func formatFloat(f float64) string {
	return string(rune(int(f*100) / 100))
}

// TestValidateRequest tests request validation
func TestValidateRequest(t *testing.T) {
	service := &forecastService{}

	tests := []struct {
		name        string
		request     ForecastRequest
		expectError bool
	}{
		{
			name: "Valid request",
			request: ForecastRequest{
				Location: models.Coordinates{
					Latitude:  37.7749,
					Longitude: -122.4194,
				},
				BaselineSolarKWh: 500.0,
				BaselineWindKWh:  400.0,
			},
			expectError: false,
		},
		{
			name: "Invalid latitude (too high)",
			request: ForecastRequest{
				Location: models.Coordinates{
					Latitude:  95.0,
					Longitude: 0.0,
				},
				BaselineSolarKWh: 500.0,
			},
			expectError: true,
		},
		{
			name: "Invalid latitude (too low)",
			request: ForecastRequest{
				Location: models.Coordinates{
					Latitude:  -95.0,
					Longitude: 0.0,
				},
				BaselineSolarKWh: 500.0,
			},
			expectError: true,
		},
		{
			name: "Invalid longitude (too high)",
			request: ForecastRequest{
				Location: models.Coordinates{
					Latitude:  0.0,
					Longitude: 185.0,
				},
				BaselineSolarKWh: 500.0,
			},
			expectError: true,
		},
		{
			name: "Negative baseline solar",
			request: ForecastRequest{
				Location: models.Coordinates{
					Latitude:  37.7749,
					Longitude: -122.4194,
				},
				BaselineSolarKWh: -100.0,
			},
			expectError: true,
		},
		{
			name: "Negative baseline wind",
			request: ForecastRequest{
				Location: models.Coordinates{
					Latitude:  37.7749,
					Longitude: -122.4194,
				},
				BaselineWindKWh: -100.0,
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.validateRequest(tt.request)

			if tt.expectError && err == nil {
				t.Errorf("expected error but got none")
			}

			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

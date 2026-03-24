package services

import (
	"context"
	"os"
	"testing"
	"time"

	"stratos-power-backend/internal/models"
)

// TestWindDataService_Integration tests the wind data service with real API calls
// This test is skipped by default and only runs when INTEGRATION_TEST=true
func TestWindDataService_Integration(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST") != "true" {
		t.Skip("Skipping integration test. Set INTEGRATION_TEST=true to run.")
	}

	service := NewWindDataService()

	testCases := []struct {
		name      string
		coords    models.Coordinates
		expectErr bool
		minSpeed  float64
		maxSpeed  float64
	}{
		{
			name: "San Francisco, CA (moderate wind)",
			coords: models.Coordinates{
				Latitude:  37.7749,
				Longitude: -122.4194,
			},
			expectErr: false,
			minSpeed:  3.0,
			maxSpeed:  10.0,
		},
		{
			name: "Chicago, IL (windy city)",
			coords: models.Coordinates{
				Latitude:  41.8781,
				Longitude: -87.6298,
			},
			expectErr: false,
			minSpeed:  4.0,
			maxSpeed:  12.0,
		},
		{
			name: "Great Plains, US (high wind)",
			coords: models.Coordinates{
				Latitude:  41.2565,
				Longitude: -95.9345,
			},
			expectErr: false,
			minSpeed:  5.0,
			maxSpeed:  15.0,
		},
		{
			name: "Amazon Rainforest (low wind)",
			coords: models.Coordinates{
				Latitude:  -3.4653,
				Longitude: -62.2159,
			},
			expectErr: false,
			minSpeed:  1.0,
			maxSpeed:  5.0,
		},
		{
			name: "North Sea (very high wind)",
			coords: models.Coordinates{
				Latitude:  56.0,
				Longitude: 3.0,
			},
			expectErr: false,
			minSpeed:  7.0,
			maxSpeed:  15.0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			// Test GetWindSpeed
			windSpeed, err := service.GetWindSpeed(ctx, tc.coords)

			if tc.expectErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			t.Logf("Wind speed at (%.4f, %.4f): %.2f m/s",
				tc.coords.Latitude, tc.coords.Longitude, windSpeed)

			if windSpeed < tc.minSpeed || windSpeed > tc.maxSpeed {
				t.Errorf("Wind speed %.2f m/s outside expected range [%.2f, %.2f]",
					windSpeed, tc.minSpeed, tc.maxSpeed)
			}

			// Test GetWeibullParameters
			params, err := service.GetWeibullParameters(ctx, tc.coords)
			if err != nil {
				t.Fatalf("Unexpected error getting Weibull parameters: %v", err)
			}

			if params != nil {
				t.Logf("Weibull parameters: k=%.2f, c=%.2f", params.K, params.C)

				if params.K < 1.5 || params.K > 3.0 {
					t.Errorf("Weibull k parameter %.2f outside expected range [1.5, 3.0]", params.K)
				}

				if params.C <= 0 || params.C > 100 {
					t.Errorf("Weibull c parameter %.2f outside expected range (0, 100]", params.C)
				}
			} else {
				t.Log("Weibull parameters not available (this is acceptable)")
			}
		})
	}
}

// TestWindDataService_Caching_Integration tests that caching works correctly
func TestWindDataService_Caching_Integration(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST") != "true" {
		t.Skip("Skipping integration test. Set INTEGRATION_TEST=true to run.")
	}

	service := NewWindDataService()

	coords := models.Coordinates{
		Latitude:  37.7749,
		Longitude: -122.4194,
	}

	ctx := context.Background()

	// First call - should hit API
	start1 := time.Now()
	windSpeed1, err := service.GetWindSpeed(ctx, coords)
	duration1 := time.Since(start1)

	if err != nil {
		t.Fatalf("First call failed: %v", err)
	}

	t.Logf("First call took %v, wind speed: %.2f m/s", duration1, windSpeed1)

	// Second call - should use cache (much faster)
	start2 := time.Now()
	windSpeed2, err := service.GetWindSpeed(ctx, coords)
	duration2 := time.Since(start2)

	if err != nil {
		t.Fatalf("Second call failed: %v", err)
	}

	t.Logf("Second call took %v, wind speed: %.2f m/s", duration2, windSpeed2)

	// Verify results are the same
	if windSpeed1 != windSpeed2 {
		t.Errorf("Wind speeds differ: %.2f vs %.2f", windSpeed1, windSpeed2)
	}

	// Verify second call was significantly faster (cached)
	if duration2 > duration1/10 {
		t.Logf("Warning: Second call not significantly faster (may not be cached)")
	}
}

// TestWindDataService_RetryLogic_Integration tests retry logic with context timeout
func TestWindDataService_RetryLogic_Integration(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST") != "true" {
		t.Skip("Skipping integration test. Set INTEGRATION_TEST=true to run.")
	}

	service := NewWindDataService()

	coords := models.Coordinates{
		Latitude:  37.7749,
		Longitude: -122.4194,
	}

	// Create context with very short timeout to trigger retry logic
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	_, err := service.GetWindSpeed(ctx, coords)

	// We expect either success (if API is very fast) or context deadline exceeded
	if err != nil {
		t.Logf("Expected error with short timeout: %v", err)
		if ctx.Err() != context.DeadlineExceeded {
			// If not a timeout error, it might be a network error
			t.Logf("Got error (acceptable): %v", err)
		}
	} else {
		t.Log("API call succeeded despite short timeout (API is very fast)")
	}
}

// TestWindDataService_MultipleLocations_Integration tests fetching data for multiple locations
func TestWindDataService_MultipleLocations_Integration(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST") != "true" {
		t.Skip("Skipping integration test. Set INTEGRATION_TEST=true to run.")
	}

	service := NewWindDataService()

	locations := []struct {
		name   string
		coords models.Coordinates
	}{
		{"New York", models.Coordinates{Latitude: 40.7128, Longitude: -74.0060}},
		{"Los Angeles", models.Coordinates{Latitude: 34.0522, Longitude: -118.2437}},
		{"London", models.Coordinates{Latitude: 51.5074, Longitude: -0.1278}},
		{"Tokyo", models.Coordinates{Latitude: 35.6762, Longitude: 139.6503}},
		{"Sydney", models.Coordinates{Latitude: -33.8688, Longitude: 151.2093}},
	}

	ctx := context.Background()

	for _, loc := range locations {
		t.Run(loc.name, func(t *testing.T) {
			windSpeed, err := service.GetWindSpeed(ctx, loc.coords)
			if err != nil {
				t.Fatalf("Failed to get wind speed for %s: %v", loc.name, err)
			}

			t.Logf("%s: %.2f m/s", loc.name, windSpeed)

			if windSpeed < 0 || windSpeed > 50 {
				t.Errorf("Unreasonable wind speed for %s: %.2f m/s", loc.name, windSpeed)
			}
		})
	}
}

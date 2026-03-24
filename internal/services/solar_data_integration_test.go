//go:build integration
// +build integration

package services

import (
	"context"
	"testing"
	"time"

	"stratos-power-backend/internal/models"
)

// TestSolarDataServiceIntegration tests the service with real NASA POWER API
// Run with: go test -tags=integration -v ./internal/services -run TestSolarDataServiceIntegration
func TestSolarDataServiceIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	service := NewSolarDataService()

	tests := []struct {
		name     string
		coords   models.Coordinates
		location string
		wantMin  float64
		wantMax  float64
	}{
		{
			name: "Los Angeles - sunny location",
			coords: models.Coordinates{
				Latitude:  34.0522,
				Longitude: -118.2437,
			},
			location: "Los Angeles, CA",
			wantMin:  5.0,
			wantMax:  7.0,
		},
		{
			name: "London - moderate location",
			coords: models.Coordinates{
				Latitude:  51.5074,
				Longitude: -0.1278,
			},
			location: "London, UK",
			wantMin:  2.5,
			wantMax:  4.5,
		},
		{
			name: "Sydney - sunny location",
			coords: models.Coordinates{
				Latitude:  -33.8688,
				Longitude: 151.2093,
			},
			location: "Sydney, Australia",
			wantMin:  4.5,
			wantMax:  6.5,
		},
		{
			name: "Equator - high irradiance",
			coords: models.Coordinates{
				Latitude:  0.0,
				Longitude: 0.0,
			},
			location: "Equator",
			wantMin:  4.0,
			wantMax:  6.5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			irradiance, err := service.GetSolarIrradiance(ctx, tt.coords)
			if err != nil {
				t.Fatalf("GetSolarIrradiance() error = %v", err)
			}

			t.Logf("%s: Solar irradiance = %.2f kWh/m²/day", tt.location, irradiance)

			if irradiance < tt.wantMin || irradiance > tt.wantMax {
				t.Errorf("GetSolarIrradiance() = %.2f, want between %.2f and %.2f for %s",
					irradiance, tt.wantMin, tt.wantMax, tt.location)
			}

			// Verify result is reasonable
			if irradiance < 0 || irradiance > 12 {
				t.Errorf("Unreasonable irradiance value: %.2f kWh/m²/day", irradiance)
			}
		})
	}
}

// TestSolarDataServiceCacheIntegration verifies caching works with real API
func TestSolarDataServiceCacheIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	service := NewSolarDataService()

	coords := models.Coordinates{
		Latitude:  37.7749,
		Longitude: -122.4194,
	}

	ctx := context.Background()

	// First call - should hit API
	start1 := time.Now()
	irradiance1, err := service.GetSolarIrradiance(ctx, coords)
	duration1 := time.Since(start1)
	if err != nil {
		t.Fatalf("First call failed: %v", err)
	}

	t.Logf("First call took %v, irradiance = %.2f kWh/m²/day", duration1, irradiance1)

	// Second call - should use cache (much faster)
	start2 := time.Now()
	irradiance2, err := service.GetSolarIrradiance(ctx, coords)
	duration2 := time.Since(start2)
	if err != nil {
		t.Fatalf("Second call failed: %v", err)
	}

	t.Logf("Second call took %v, irradiance = %.2f kWh/m²/day", duration2, irradiance2)

	// Verify values match
	if irradiance1 != irradiance2 {
		t.Errorf("Cached value mismatch: %.2f != %.2f", irradiance1, irradiance2)
	}

	// Verify second call was significantly faster (cached)
	if duration2 > duration1/10 {
		t.Logf("Warning: Second call not significantly faster (cache may not be working)")
	}
}

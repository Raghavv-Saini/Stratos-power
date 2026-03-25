package services

import (
	"context"
	"testing"

	"stratos-power-backend/internal/models"
)

func TestGetSolarOptimization(t *testing.T) {
	// Create a solar service with nil dependencies (not needed for optimization)
	service := &solarService{}

	tests := []struct {
		name                string
		location            models.Coordinates
		expectedTilt        float64
		expectedOrientation string
		expectedImprovement float64
	}{
		{
			name: "Northern hemisphere - San Francisco",
			location: models.Coordinates{
				Latitude:  37.7749,
				Longitude: -122.4194,
			},
			expectedTilt:        37.77, // abs(37.7749) = 37.7749, rounded to 37.77
			expectedOrientation: "South",
			expectedImprovement: 15.0,
		},
		{
			name: "Southern hemisphere - Sydney",
			location: models.Coordinates{
				Latitude:  -33.8688,
				Longitude: 151.2093,
			},
			expectedTilt:        33.87, // abs(-33.8688) = 33.8688, rounded to 33.87
			expectedOrientation: "North",
			expectedImprovement: 15.0,
		},
		{
			name: "Equator",
			location: models.Coordinates{
				Latitude:  0.0,
				Longitude: 0.0,
			},
			expectedTilt:        0.0,
			expectedOrientation: "South", // Default for latitude 0
			expectedImprovement: 15.0,
		},
		{
			name: "High latitude - Oslo",
			location: models.Coordinates{
				Latitude:  59.9139,
				Longitude: 10.7522,
			},
			expectedTilt:        59.91, // abs(59.9139) = 59.9139, rounded to 59.91
			expectedOrientation: "South",
			expectedImprovement: 15.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := service.GetSolarOptimization(context.Background(), tt.location)
			if err != nil {
				t.Fatalf("GetSolarOptimization() error = %v", err)
			}

			if result.OptimalTilt != tt.expectedTilt {
				t.Errorf("OptimalTilt = %v, want %v", result.OptimalTilt, tt.expectedTilt)
			}

			if result.OptimalOrientation != tt.expectedOrientation {
				t.Errorf("OptimalOrientation = %v, want %v", result.OptimalOrientation, tt.expectedOrientation)
			}

			if result.ImprovementPercentage != tt.expectedImprovement {
				t.Errorf("ImprovementPercentage = %v, want %v", result.ImprovementPercentage, tt.expectedImprovement)
			}
		})
	}
}

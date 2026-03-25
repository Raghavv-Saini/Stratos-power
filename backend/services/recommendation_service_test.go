package services

import (
	"context"
	"strings"
	"testing"

	"stratos-power-backend/backend/models"
)

func TestGenerateRecommendation(t *testing.T) {
	service := NewRecommendationService()
	ctx := context.Background()

	tests := []struct {
		name                      string
		solar                     models.SolarEstimate
		wind                      models.WindEstimate
		expectedType              string
		expectedReasoningContains []string
	}{
		{
			name: "Hybrid - both viable",
			solar: models.SolarEstimate{
				Irradiance: 5.5, // > 4.5 threshold
			},
			wind: models.WindEstimate{
				AvgWindSpeed: 7.2, // > 6.0 threshold
			},
			expectedType: "hybrid",
			expectedReasoningContains: []string{
				"Both solar and wind resources are viable",
				"5.50 kWh/m²/day",
				"7.20 m/s",
				"hybrid system",
			},
		},
		{
			name: "Solar only - wind not viable",
			solar: models.SolarEstimate{
				Irradiance: 6.0, // > 4.5 threshold
			},
			wind: models.WindEstimate{
				AvgWindSpeed: 4.5, // < 6.0 threshold
			},
			expectedType: "solar",
			expectedReasoningContains: []string{
				"Solar energy is the recommended option",
				"6.00 kWh/m²/day",
				"4.50 m/s",
				"solar-only",
			},
		},
		{
			name: "Wind only - solar not viable",
			solar: models.SolarEstimate{
				Irradiance: 3.8, // < 4.5 threshold
			},
			wind: models.WindEstimate{
				AvgWindSpeed: 8.0, // > 6.0 threshold
			},
			expectedType: "wind",
			expectedReasoningContains: []string{
				"Wind energy is the recommended option",
				"8.00 m/s",
				"3.80 kWh/m²/day",
				"wind-only",
			},
		},
		{
			name: "None - neither viable",
			solar: models.SolarEstimate{
				Irradiance: 3.2, // < 4.5 threshold
			},
			wind: models.WindEstimate{
				AvgWindSpeed: 4.8, // < 6.0 threshold
			},
			expectedType: "none",
			expectedReasoningContains: []string{
				"not recommended",
				"3.20 kWh/m²/day",
				"4.80 m/s",
				"not justify the installation costs",
			},
		},
		{
			name: "Hybrid - exactly at thresholds (edge case)",
			solar: models.SolarEstimate{
				Irradiance: 4.51, // just above 4.5 threshold
			},
			wind: models.WindEstimate{
				AvgWindSpeed: 6.01, // just above 6.0 threshold
			},
			expectedType: "hybrid",
			expectedReasoningContains: []string{
				"Both solar and wind resources are viable",
				"hybrid system",
			},
		},
		{
			name: "None - exactly at thresholds (edge case)",
			solar: models.SolarEstimate{
				Irradiance: 4.5, // exactly at threshold (not greater)
			},
			wind: models.WindEstimate{
				AvgWindSpeed: 6.0, // exactly at threshold (not greater)
			},
			expectedType: "none",
			expectedReasoningContains: []string{
				"not recommended",
			},
		},
		{
			name: "Solar only - high irradiance, low wind",
			solar: models.SolarEstimate{
				Irradiance: 7.5, // very high
			},
			wind: models.WindEstimate{
				AvgWindSpeed: 2.0, // very low
			},
			expectedType: "solar",
			expectedReasoningContains: []string{
				"Solar energy is the recommended option",
				"7.50 kWh/m²/day",
			},
		},
		{
			name: "Wind only - high wind, low irradiance",
			solar: models.SolarEstimate{
				Irradiance: 2.0, // very low
			},
			wind: models.WindEstimate{
				AvgWindSpeed: 10.5, // very high
			},
			expectedType: "wind",
			expectedReasoningContains: []string{
				"Wind energy is the recommended option",
				"10.50 m/s",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recommendation, err := service.GenerateRecommendation(ctx, tt.solar, tt.wind)

			if err != nil {
				t.Fatalf("GenerateRecommendation() error = %v", err)
			}

			if recommendation == nil {
				t.Fatal("GenerateRecommendation() returned nil recommendation")
			}

			if recommendation.Type != tt.expectedType {
				t.Errorf("Type = %v, want %v", recommendation.Type, tt.expectedType)
			}

			if recommendation.Reasoning == "" {
				t.Error("Reasoning is empty")
			}

			// Check that reasoning contains expected phrases
			for _, phrase := range tt.expectedReasoningContains {
				if !strings.Contains(recommendation.Reasoning, phrase) {
					t.Errorf("Reasoning does not contain expected phrase: %q\nReasoning: %s", phrase, recommendation.Reasoning)
				}
			}
		})
	}
}

func TestGenerateRecommendation_ThresholdBoundaries(t *testing.T) {
	service := NewRecommendationService()
	ctx := context.Background()

	// Test solar threshold boundary
	t.Run("Solar threshold boundary - just below", func(t *testing.T) {
		solar := models.SolarEstimate{Irradiance: 4.49}
		wind := models.WindEstimate{AvgWindSpeed: 7.0}

		rec, err := service.GenerateRecommendation(ctx, solar, wind)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if rec.Type != "wind" {
			t.Errorf("Expected 'wind' recommendation, got %q", rec.Type)
		}
	})

	t.Run("Solar threshold boundary - just above", func(t *testing.T) {
		solar := models.SolarEstimate{Irradiance: 4.51}
		wind := models.WindEstimate{AvgWindSpeed: 5.0}

		rec, err := service.GenerateRecommendation(ctx, solar, wind)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if rec.Type != "solar" {
			t.Errorf("Expected 'solar' recommendation, got %q", rec.Type)
		}
	})

	// Test wind threshold boundary
	t.Run("Wind threshold boundary - just below", func(t *testing.T) {
		solar := models.SolarEstimate{Irradiance: 5.0}
		wind := models.WindEstimate{AvgWindSpeed: 5.99}

		rec, err := service.GenerateRecommendation(ctx, solar, wind)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if rec.Type != "solar" {
			t.Errorf("Expected 'solar' recommendation, got %q", rec.Type)
		}
	})

	t.Run("Wind threshold boundary - just above", func(t *testing.T) {
		solar := models.SolarEstimate{Irradiance: 4.0}
		wind := models.WindEstimate{AvgWindSpeed: 6.01}

		rec, err := service.GenerateRecommendation(ctx, solar, wind)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if rec.Type != "wind" {
			t.Errorf("Expected 'wind' recommendation, got %q", rec.Type)
		}
	})
}

func TestGenerateRecommendation_ReasoningQuality(t *testing.T) {
	service := NewRecommendationService()
	ctx := context.Background()

	solar := models.SolarEstimate{Irradiance: 5.5}
	wind := models.WindEstimate{AvgWindSpeed: 7.2}

	rec, err := service.GenerateRecommendation(ctx, solar, wind)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify reasoning includes actual values
	if !strings.Contains(rec.Reasoning, "5.50") {
		t.Error("Reasoning should include solar irradiance value")
	}

	if !strings.Contains(rec.Reasoning, "7.20") {
		t.Error("Reasoning should include wind speed value")
	}

	// Verify reasoning includes thresholds
	if !strings.Contains(rec.Reasoning, "4.5") {
		t.Error("Reasoning should include solar threshold")
	}

	if !strings.Contains(rec.Reasoning, "6.0") {
		t.Error("Reasoning should include wind threshold")
	}

	// Verify reasoning is descriptive (not just a single word)
	if len(rec.Reasoning) < 50 {
		t.Errorf("Reasoning seems too short (%d chars), should be descriptive", len(rec.Reasoning))
	}
}

func TestGenerateRecommendation_ZeroValues(t *testing.T) {
	service := NewRecommendationService()
	ctx := context.Background()

	solar := models.SolarEstimate{Irradiance: 0}
	wind := models.WindEstimate{AvgWindSpeed: 0}

	rec, err := service.GenerateRecommendation(ctx, solar, wind)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if rec.Type != "none" {
		t.Errorf("Expected 'none' recommendation for zero values, got %q", rec.Type)
	}

	if !strings.Contains(rec.Reasoning, "not recommended") {
		t.Error("Reasoning should indicate not recommended")
	}
}

func TestGenerateRecommendation_ExtremeValues(t *testing.T) {
	service := NewRecommendationService()
	ctx := context.Background()

	t.Run("Extremely high values", func(t *testing.T) {
		solar := models.SolarEstimate{Irradiance: 10.0}
		wind := models.WindEstimate{AvgWindSpeed: 15.0}

		rec, err := service.GenerateRecommendation(ctx, solar, wind)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if rec.Type != "hybrid" {
			t.Errorf("Expected 'hybrid' recommendation for extreme values, got %q", rec.Type)
		}
	})

	t.Run("Negative values (invalid but should handle)", func(t *testing.T) {
		solar := models.SolarEstimate{Irradiance: -1.0}
		wind := models.WindEstimate{AvgWindSpeed: -1.0}

		rec, err := service.GenerateRecommendation(ctx, solar, wind)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if rec.Type != "none" {
			t.Errorf("Expected 'none' recommendation for negative values, got %q", rec.Type)
		}
	})
}

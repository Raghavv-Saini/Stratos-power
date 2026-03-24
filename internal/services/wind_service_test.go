package services

import (
	"context"
	"fmt"
	"math"
	"testing"

	"stratos-power-backend/internal/models"
)

// Mock wind data service for testing
type mockWindDataService struct {
	windSpeed     float64
	weibullParams *WeibullParams
	err           error
}

func (m *mockWindDataService) GetWindSpeed(ctx context.Context, coords models.Coordinates) (float64, error) {
	if m.err != nil {
		return 0, m.err
	}
	return m.windSpeed, nil
}

func (m *mockWindDataService) GetWeibullParameters(ctx context.Context, coords models.Coordinates) (*WeibullParams, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.weibullParams, nil
}

// Mock weather service for testing
type mockWeatherServiceForWind struct {
	realTimeWindSpeed float64
	hasRealTimeWind   bool
	err               error
}

func (m *mockWeatherServiceForWind) GetCurrentWeather(ctx context.Context, coords models.Coordinates) (*models.WeatherData, error) {
	return nil, nil
}

func (m *mockWeatherServiceForWind) GetCloudCover(ctx context.Context, coords models.Coordinates) (float64, error) {
	return 0, nil
}

func (m *mockWeatherServiceForWind) GetRealTimeWindSpeed(ctx context.Context, coords models.Coordinates) (float64, error) {
	if m.err != nil {
		return 0, m.err
	}
	if !m.hasRealTimeWind {
		return 0, fmt.Errorf("no real-time wind data available")
	}
	return m.realTimeWindSpeed, nil
}

func TestCalculateWindEnergy(t *testing.T) {
	tests := []struct {
		name             string
		request          WindEnergyRequest
		mockWindSpeed    float64
		mockRealTimeWind float64
		hasRealTimeWind  bool
		expectError      bool
		validateOutput   func(*testing.T, *WindEnergyResponse)
	}{
		{
			name: "Basic wind energy calculation with default config",
			request: WindEnergyRequest{
				Location: models.Coordinates{Latitude: 40.0, Longitude: -105.0},
				Config:   models.WindConfig{},
			},
			mockWindSpeed: 7.0,
			expectError:   false,
			validateOutput: func(t *testing.T, resp *WindEnergyResponse) {
				if resp.Estimate.AvgWindSpeed != 7.0 {
					t.Errorf("Expected avg wind speed 7.0, got %.2f", resp.Estimate.AvgWindSpeed)
				}
				if resp.Estimate.DailyOutput <= 0 {
					t.Errorf("Expected positive daily output, got %.2f", resp.Estimate.DailyOutput)
				}
				if resp.Estimate.MonthlyOutput <= 0 {
					t.Errorf("Expected positive monthly output, got %.2f", resp.Estimate.MonthlyOutput)
				}
				if resp.Estimate.CapacityFactor <= 0 || resp.Estimate.CapacityFactor > 0.6 {
					t.Errorf("Expected capacity factor in range (0, 0.6], got %.2f", resp.Estimate.CapacityFactor)
				}
			},
		},
		{
			name: "Wind energy with custom turbine config",
			request: WindEnergyRequest{
				Location: models.Coordinates{Latitude: 35.0, Longitude: -120.0},
				Config: models.WindConfig{
					RotorDiameter:  12.0,
					Efficiency:     40.0,
					HubHeight:      15.0,
					RatedPower:     5000.0,
					CapacityFactor: 0.35,
				},
			},
			mockWindSpeed: 8.0,
			expectError:   false,
			validateOutput: func(t *testing.T, resp *WindEnergyResponse) {
				if resp.Estimate.CapacityFactor != 0.35 {
					t.Errorf("Expected capacity factor 0.35, got %.2f", resp.Estimate.CapacityFactor)
				}
				// Check that hub height adjustment was applied
				if resp.Estimate.AdjustedWindSpeed <= resp.Estimate.AvgWindSpeed {
					t.Errorf("Expected adjusted wind speed > avg wind speed due to hub height")
				}
			},
		},
		{
			name: "Wind speed adjustment for hub height",
			request: WindEnergyRequest{
				Location: models.Coordinates{Latitude: 40.0, Longitude: -105.0},
				Config: models.WindConfig{
					HubHeight: 20.0, // Higher than reference height (10m)
				},
			},
			mockWindSpeed: 6.0,
			expectError:   false,
			validateOutput: func(t *testing.T, resp *WindEnergyResponse) {
				// V = V_ref × (H / H_ref)^0.14
				expectedAdjusted := 6.0 * math.Pow(20.0/10.0, 0.14)
				if math.Abs(resp.Estimate.AdjustedWindSpeed-expectedAdjusted) > 0.01 {
					t.Errorf("Expected adjusted wind speed %.2f, got %.2f", expectedAdjusted, resp.Estimate.AdjustedWindSpeed)
				}
			},
		},
		{
			name: "Low wind speed - below cut-in",
			request: WindEnergyRequest{
				Location: models.Coordinates{Latitude: 40.0, Longitude: -105.0},
				Config:   models.WindConfig{},
			},
			mockWindSpeed: 2.0, // Below 3 m/s cut-in speed
			expectError:   false,
			validateOutput: func(t *testing.T, resp *WindEnergyResponse) {
				if resp.Estimate.OperatingStatus != "below-cutIn" {
					t.Errorf("Expected operating status 'below-cutIn', got '%s'", resp.Estimate.OperatingStatus)
				}
			},
		},
		{
			name: "High wind speed - rated power",
			request: WindEnergyRequest{
				Location: models.Coordinates{Latitude: 40.0, Longitude: -105.0},
				Config: models.WindConfig{
					RatedPower: 5000.0,
				},
			},
			mockWindSpeed: 16.0, // Above 15 m/s rated speed
			expectError:   false,
			validateOutput: func(t *testing.T, resp *WindEnergyResponse) {
				if resp.Estimate.OperatingStatus != "rated" {
					t.Errorf("Expected operating status 'rated', got '%s'", resp.Estimate.OperatingStatus)
				}
			},
		},
		{
			name: "Very high wind speed - shutdown",
			request: WindEnergyRequest{
				Location: models.Coordinates{Latitude: 40.0, Longitude: -105.0},
				Config:   models.WindConfig{},
			},
			mockWindSpeed: 26.0, // Above 25 m/s shutdown speed
			expectError:   false,
			validateOutput: func(t *testing.T, resp *WindEnergyResponse) {
				if resp.Estimate.OperatingStatus != "shutdown" {
					t.Errorf("Expected operating status 'shutdown', got '%s'", resp.Estimate.OperatingStatus)
				}
			},
		},
		{
			name: "Weather-adjusted output with real-time wind",
			request: WindEnergyRequest{
				Location: models.Coordinates{Latitude: 40.0, Longitude: -105.0},
				Config:   models.WindConfig{},
			},
			mockWindSpeed:    6.0,
			mockRealTimeWind: 8.0, // Higher than average
			hasRealTimeWind:  true,
			expectError:      false,
			validateOutput: func(t *testing.T, resp *WindEnergyResponse) {
				// Weather-adjusted output should be higher than base output
				if resp.Estimate.WeatherAdjustedOutput <= resp.Estimate.MonthlyOutput {
					t.Errorf("Expected weather-adjusted output > base output when real-time wind is higher")
				}
			},
		},
		{
			name: "Uncertainty factor applied",
			request: WindEnergyRequest{
				Location:          models.Coordinates{Latitude: 40.0, Longitude: -105.0},
				Config:            models.WindConfig{},
				UncertaintyFactor: floatPtr(0.85),
			},
			mockWindSpeed: 7.0,
			expectError:   false,
			validateOutput: func(t *testing.T, resp *WindEnergyResponse) {
				if resp.Estimate.UncertaintyFactor != 0.85 {
					t.Errorf("Expected uncertainty factor 0.85, got %.2f", resp.Estimate.UncertaintyFactor)
				}
				// Final output should be less than weather-adjusted output
				if resp.Estimate.FinalOutput >= resp.Estimate.WeatherAdjustedOutput {
					t.Errorf("Expected final output < weather-adjusted output due to uncertainty factor")
				}
			},
		},
		{
			name: "Invalid latitude",
			request: WindEnergyRequest{
				Location: models.Coordinates{Latitude: 100.0, Longitude: -105.0},
				Config:   models.WindConfig{},
			},
			expectError: true,
		},
		{
			name: "Invalid rotor diameter",
			request: WindEnergyRequest{
				Location: models.Coordinates{Latitude: 40.0, Longitude: -105.0},
				Config: models.WindConfig{
					RotorDiameter: -5.0,
				},
			},
			expectError: true,
		},
		{
			name: "Invalid efficiency",
			request: WindEnergyRequest{
				Location: models.Coordinates{Latitude: 40.0, Longitude: -105.0},
				Config: models.WindConfig{
					Efficiency: 150.0,
				},
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create mock services
			mockWindData := &mockWindDataService{
				windSpeed: tt.mockWindSpeed,
			}
			mockWeather := &mockWeatherServiceForWind{
				realTimeWindSpeed: tt.mockRealTimeWind,
				hasRealTimeWind:   tt.hasRealTimeWind,
			}

			// Create wind service
			service := NewWindService(mockWindData, mockWeather)

			// Execute calculation
			ctx := context.Background()
			resp, err := service.CalculateWindEnergy(ctx, tt.request)

			// Check error expectation
			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			// Validate output
			if tt.validateOutput != nil {
				tt.validateOutput(t, resp)
			}

			// Common validations
			if resp.Estimate.UncertaintyFactor < 0.5 || resp.Estimate.UncertaintyFactor > 1.0 {
				t.Errorf("Uncertainty factor out of range: %.2f", resp.Estimate.UncertaintyFactor)
			}

			if resp.Assumptions.DataSource == "" {
				t.Errorf("Data source should not be empty")
			}
		})
	}
}

func TestGetWindOptimization(t *testing.T) {
	tests := []struct {
		name          string
		location      models.Coordinates
		mockWindSpeed float64
		expectError   bool
		validateOpt   func(*testing.T, *models.WindOptimization)
	}{
		{
			name:          "Low wind area optimization",
			location:      models.Coordinates{Latitude: 40.0, Longitude: -105.0},
			mockWindSpeed: 4.0,
			expectError:   false,
			validateOpt: func(t *testing.T, opt *models.WindOptimization) {
				// Low wind should suggest higher hub height and larger rotor
				if opt.OptimalHubHeight < 15.0 {
					t.Errorf("Expected higher hub height for low wind, got %.2f", opt.OptimalHubHeight)
				}
				if opt.OptimalRotorDiameter < 12.0 {
					t.Errorf("Expected larger rotor for low wind, got %.2f", opt.OptimalRotorDiameter)
				}
				if opt.ImprovementPercentage < 25.0 {
					t.Errorf("Expected higher improvement for low wind, got %.2f", opt.ImprovementPercentage)
				}
			},
		},
		{
			name:          "High wind area optimization",
			location:      models.Coordinates{Latitude: 40.0, Longitude: -105.0},
			mockWindSpeed: 8.0,
			expectError:   false,
			validateOpt: func(t *testing.T, opt *models.WindOptimization) {
				// High wind can use lower hub height and smaller rotor
				if opt.OptimalHubHeight > 15.0 {
					t.Errorf("Expected lower hub height for high wind, got %.2f", opt.OptimalHubHeight)
				}
				if opt.ImprovementPercentage > 20.0 {
					t.Errorf("Expected lower improvement for high wind, got %.2f", opt.ImprovementPercentage)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create mock services
			mockWindData := &mockWindDataService{
				windSpeed: tt.mockWindSpeed,
			}
			mockWeather := &mockWeatherServiceForWind{}

			// Create wind service
			service := NewWindService(mockWindData, mockWeather)

			// Execute optimization
			ctx := context.Background()
			opt, err := service.GetWindOptimization(ctx, tt.location)

			// Check error expectation
			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			// Validate optimization
			if tt.validateOpt != nil {
				tt.validateOpt(t, opt)
			}
		})
	}
}

func TestCalculateCapacityFactor(t *testing.T) {
	tests := []struct {
		avgWindSpeed float64
		expectedCF   float64
		tolerance    float64
	}{
		{avgWindSpeed: 3.0, expectedCF: 0.20, tolerance: 0.01},
		{avgWindSpeed: 5.0, expectedCF: 0.20, tolerance: 0.01},
		{avgWindSpeed: 6.0, expectedCF: 0.25, tolerance: 0.02},
		{avgWindSpeed: 7.0, expectedCF: 0.30, tolerance: 0.01},
		{avgWindSpeed: 8.0, expectedCF: 0.35, tolerance: 0.02},
		{avgWindSpeed: 10.0, expectedCF: 0.40, tolerance: 0.01},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("WindSpeed_%.1f", tt.avgWindSpeed), func(t *testing.T) {
			cf := calculateCapacityFactor(tt.avgWindSpeed)
			if math.Abs(cf-tt.expectedCF) > tt.tolerance {
				t.Errorf("For wind speed %.1f m/s, expected CF %.2f, got %.2f", tt.avgWindSpeed, tt.expectedCF, cf)
			}
		})
	}
}

func TestApplyDefaults(t *testing.T) {
	service := &windService{}

	tests := []struct {
		name     string
		input    models.WindConfig
		expected models.WindConfig
	}{
		{
			name:  "All defaults",
			input: models.WindConfig{},
			expected: models.WindConfig{
				RotorDiameter: 10.0,
				Efficiency:    35.0,
				HubHeight:     10.0,
			},
		},
		{
			name: "Partial defaults",
			input: models.WindConfig{
				RotorDiameter: 12.0,
			},
			expected: models.WindConfig{
				RotorDiameter: 12.0,
				Efficiency:    35.0,
				HubHeight:     10.0,
			},
		},
		{
			name: "No defaults needed",
			input: models.WindConfig{
				RotorDiameter:  15.0,
				Efficiency:     40.0,
				HubHeight:      20.0,
				RatedPower:     5000.0,
				CapacityFactor: 0.35,
			},
			expected: models.WindConfig{
				RotorDiameter:  15.0,
				Efficiency:     40.0,
				HubHeight:      20.0,
				RatedPower:     5000.0,
				CapacityFactor: 0.35,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.applyDefaults(tt.input)
			if result.RotorDiameter != tt.expected.RotorDiameter {
				t.Errorf("Expected rotor diameter %.2f, got %.2f", tt.expected.RotorDiameter, result.RotorDiameter)
			}
			if result.Efficiency != tt.expected.Efficiency {
				t.Errorf("Expected efficiency %.2f, got %.2f", tt.expected.Efficiency, result.Efficiency)
			}
			if result.HubHeight != tt.expected.HubHeight {
				t.Errorf("Expected hub height %.2f, got %.2f", tt.expected.HubHeight, result.HubHeight)
			}
		})
	}
}

// Helper function
func floatPtr(f float64) *float64 {
	return &f
}

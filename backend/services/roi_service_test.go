package services

import (
	"context"
	"math"
	"testing"
)

func TestCalculateROI(t *testing.T) {
	service := NewROIService()
	ctx := context.Background()

	tests := []struct {
		name                string
		request             ROIRequest
		expectedPayback     float64
		expectedMonthlySave float64
		expectedAnnualSave  float64
		expectError         bool
		errorContains       string
	}{
		{
			name: "Valid ROI calculation",
			request: ROIRequest{
				MonthlyEnergyOutput: 500.0,
				InstallationCost:    15000.0,
				ElectricityRate:     0.12,
			},
			expectedPayback:     20.83, // 15000 / (500 * 0.12 * 12)
			expectedMonthlySave: 60.0,  // 500 * 0.12
			expectedAnnualSave:  720.0, // 60 * 12
			expectError:         false,
		},
		{
			name: "High electricity rate",
			request: ROIRequest{
				MonthlyEnergyOutput: 600.0,
				InstallationCost:    20000.0,
				ElectricityRate:     0.25,
			},
			expectedPayback:     11.11, // 20000 / (600 * 0.25 * 12)
			expectedMonthlySave: 150.0, // 600 * 0.25
			expectedAnnualSave:  1800.0,
			expectError:         false,
		},
		{
			name: "Low installation cost",
			request: ROIRequest{
				MonthlyEnergyOutput: 400.0,
				InstallationCost:    5000.0,
				ElectricityRate:     0.10,
			},
			expectedPayback:     10.42, // 5000 / (400 * 0.10 * 12)
			expectedMonthlySave: 40.0,
			expectedAnnualSave:  480.0,
			expectError:         false,
		},
		{
			name: "Zero monthly output - infinite payback",
			request: ROIRequest{
				MonthlyEnergyOutput: 0.0,
				InstallationCost:    10000.0,
				ElectricityRate:     0.15,
			},
			expectedPayback:     math.Inf(1),
			expectedMonthlySave: 0.0,
			expectedAnnualSave:  0.0,
			expectError:         false,
		},
		{
			name: "Negative installation cost",
			request: ROIRequest{
				MonthlyEnergyOutput: 500.0,
				InstallationCost:    -1000.0,
				ElectricityRate:     0.12,
			},
			expectError:   true,
			errorContains: "installation cost must be positive",
		},
		{
			name: "Zero installation cost",
			request: ROIRequest{
				MonthlyEnergyOutput: 500.0,
				InstallationCost:    0.0,
				ElectricityRate:     0.12,
			},
			expectError:   true,
			errorContains: "installation cost must be positive",
		},
		{
			name: "Negative electricity rate",
			request: ROIRequest{
				MonthlyEnergyOutput: 500.0,
				InstallationCost:    15000.0,
				ElectricityRate:     -0.12,
			},
			expectError:   true,
			errorContains: "electricity rate must be positive",
		},
		{
			name: "Zero electricity rate",
			request: ROIRequest{
				MonthlyEnergyOutput: 500.0,
				InstallationCost:    15000.0,
				ElectricityRate:     0.0,
			},
			expectError:   true,
			errorContains: "electricity rate must be positive",
		},
		{
			name: "Negative monthly output",
			request: ROIRequest{
				MonthlyEnergyOutput: -100.0,
				InstallationCost:    15000.0,
				ElectricityRate:     0.12,
			},
			expectError:   true,
			errorContains: "monthly energy output cannot be negative",
		},
		{
			name: "Very small values - precision test",
			request: ROIRequest{
				MonthlyEnergyOutput: 0.5,
				InstallationCost:    100.0,
				ElectricityRate:     0.01,
			},
			expectedPayback:     1666.67, // 100 / (0.5 * 0.01 * 12) = 100 / 0.06
			expectedMonthlySave: 0.01,    // 0.5 * 0.01 = 0.005, rounded to 0.01
			expectedAnnualSave:  0.06,    // 0.01 * 12 = 0.06
			expectError:         false,
		},
		{
			name: "Large values",
			request: ROIRequest{
				MonthlyEnergyOutput: 10000.0,
				InstallationCost:    500000.0,
				ElectricityRate:     0.30,
			},
			expectedPayback:     13.89,   // 500000 / (10000 * 0.30 * 12)
			expectedMonthlySave: 3000.0,  // 10000 * 0.30
			expectedAnnualSave:  36000.0, // 3000 * 12
			expectError:         false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := service.CalculateROI(ctx, tt.request)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error containing '%s', got nil", tt.errorContains)
				} else if tt.errorContains != "" && !contains(err.Error(), tt.errorContains) {
					t.Errorf("Expected error containing '%s', got '%s'", tt.errorContains, err.Error())
				}
				return
			}

			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result == nil {
				t.Fatal("Expected result, got nil")
			}

			// Check payback period
			if math.IsInf(tt.expectedPayback, 1) {
				if !math.IsInf(result.PaybackPeriod, 1) {
					t.Errorf("Expected infinite payback period, got %.2f", result.PaybackPeriod)
				}
			} else if !floatEquals(result.PaybackPeriod, tt.expectedPayback, 0.01) {
				t.Errorf("PaybackPeriod = %.2f, want %.2f", result.PaybackPeriod, tt.expectedPayback)
			}

			// Check monthly savings
			if !floatEquals(result.MonthlySavings, tt.expectedMonthlySave, 0.01) {
				t.Errorf("MonthlySavings = %.2f, want %.2f", result.MonthlySavings, tt.expectedMonthlySave)
			}

			// Check annual savings
			if !floatEquals(result.AnnualSavings, tt.expectedAnnualSave, 0.01) {
				t.Errorf("AnnualSavings = %.2f, want %.2f", result.AnnualSavings, tt.expectedAnnualSave)
			}
		})
	}
}

func TestRoundToTwoDecimals(t *testing.T) {
	tests := []struct {
		name     string
		input    float64
		expected float64
	}{
		{"Round up", 10.556, 10.56},
		{"Round down", 10.554, 10.55},
		{"No rounding needed", 10.50, 10.50},
		{"Zero", 0.0, 0.0},
		{"Negative round up", -10.556, -10.56},
		{"Negative round down", -10.554, -10.55},
		{"Very small", 0.001, 0.0},
		{"Very large", 123456.789, 123456.79},
		{"Infinity", math.Inf(1), math.Inf(1)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := roundToTwoDecimals(tt.input)
			if math.IsInf(tt.expected, 1) {
				if !math.IsInf(result, 1) {
					t.Errorf("roundToTwoDecimals(%f) = %f, want +Inf", tt.input, result)
				}
			} else if result != tt.expected {
				t.Errorf("roundToTwoDecimals(%f) = %f, want %f", tt.input, result, tt.expected)
			}
		})
	}
}

func TestValidateROIRequest(t *testing.T) {
	tests := []struct {
		name          string
		request       ROIRequest
		expectError   bool
		errorContains string
	}{
		{
			name: "Valid request",
			request: ROIRequest{
				MonthlyEnergyOutput: 500.0,
				InstallationCost:    15000.0,
				ElectricityRate:     0.12,
			},
			expectError: false,
		},
		{
			name: "Negative installation cost",
			request: ROIRequest{
				MonthlyEnergyOutput: 500.0,
				InstallationCost:    -1000.0,
				ElectricityRate:     0.12,
			},
			expectError:   true,
			errorContains: "installation cost must be positive",
		},
		{
			name: "Zero installation cost",
			request: ROIRequest{
				MonthlyEnergyOutput: 500.0,
				InstallationCost:    0.0,
				ElectricityRate:     0.12,
			},
			expectError:   true,
			errorContains: "installation cost must be positive",
		},
		{
			name: "Negative electricity rate",
			request: ROIRequest{
				MonthlyEnergyOutput: 500.0,
				InstallationCost:    15000.0,
				ElectricityRate:     -0.12,
			},
			expectError:   true,
			errorContains: "electricity rate must be positive",
		},
		{
			name: "Zero electricity rate",
			request: ROIRequest{
				MonthlyEnergyOutput: 500.0,
				InstallationCost:    15000.0,
				ElectricityRate:     0.0,
			},
			expectError:   true,
			errorContains: "electricity rate must be positive",
		},
		{
			name: "Negative monthly output",
			request: ROIRequest{
				MonthlyEnergyOutput: -100.0,
				InstallationCost:    15000.0,
				ElectricityRate:     0.12,
			},
			expectError:   true,
			errorContains: "monthly energy output cannot be negative",
		},
		{
			name: "Zero monthly output is valid",
			request: ROIRequest{
				MonthlyEnergyOutput: 0.0,
				InstallationCost:    15000.0,
				ElectricityRate:     0.12,
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateROIRequest(tt.request)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error containing '%s', got nil", tt.errorContains)
				} else if tt.errorContains != "" && !contains(err.Error(), tt.errorContains) {
					t.Errorf("Expected error containing '%s', got '%s'", tt.errorContains, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error, got: %v", err)
				}
			}
		})
	}
}

// Helper function to compare floats with tolerance
func floatEquals(a, b, tolerance float64) bool {
	return math.Abs(a-b) <= tolerance
}

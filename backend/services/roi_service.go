package services

import (
	"context"
	"errors"
	"fmt"
	"math"

	"stratos-power-backend/backend/models"
)

// ROIRequest represents the input parameters for ROI calculation
type ROIRequest struct {
	MonthlyEnergyOutput float64 // kWh
	InstallationCost    float64 // currency
	ElectricityRate     float64 // currency per kWh
}

// ROIService defines the interface for ROI calculations
type ROIService interface {
	CalculateROI(ctx context.Context, req ROIRequest) (*models.ROIAnalysis, error)
}

// roiService implements the ROIService interface
type roiService struct{}

// NewROIService creates a new instance of ROIService
func NewROIService() ROIService {
	return &roiService{}
}

// CalculateROI computes return on investment metrics
func (s *roiService) CalculateROI(ctx context.Context, req ROIRequest) (*models.ROIAnalysis, error) {
	// Validate positive installation cost
	if req.InstallationCost <= 0 {
		return nil, errors.New("installation cost must be positive")
	}

	// Validate positive electricity rate
	if req.ElectricityRate <= 0 {
		return nil, errors.New("electricity rate must be positive")
	}

	// Validate non-negative monthly energy output
	if req.MonthlyEnergyOutput < 0 {
		return nil, errors.New("monthly energy output cannot be negative")
	}

	// Calculate monthly savings: monthly_output × electricity_rate
	monthlySavings := req.MonthlyEnergyOutput * req.ElectricityRate

	// Calculate annual savings: monthly_savings × 12
	annualSavings := monthlySavings * 12

	// Calculate payback period: installation_cost / annual_savings
	var paybackPeriod float64
	if annualSavings > 0 {
		paybackPeriod = req.InstallationCost / annualSavings
	} else {
		// If no savings, payback period is infinite (represented as a very large number)
		paybackPeriod = math.Inf(1)
	}

	// Format all financial metrics with two decimal precision
	return &models.ROIAnalysis{
		PaybackPeriod:  roundToTwoDecimals(paybackPeriod),
		MonthlySavings: roundToTwoDecimals(monthlySavings),
		AnnualSavings:  roundToTwoDecimals(annualSavings),
	}, nil
}

// roundToTwoDecimals rounds a float64 to two decimal places
func roundToTwoDecimals(value float64) float64 {
	// Handle infinity case
	if math.IsInf(value, 1) {
		return value
	}
	return math.Round(value*100) / 100
}

// ValidateROIRequest validates the ROI request parameters
func ValidateROIRequest(req ROIRequest) error {
	if req.InstallationCost <= 0 {
		return fmt.Errorf("installation cost must be positive, got: %.2f", req.InstallationCost)
	}
	if req.ElectricityRate <= 0 {
		return fmt.Errorf("electricity rate must be positive, got: %.2f", req.ElectricityRate)
	}
	if req.MonthlyEnergyOutput < 0 {
		return fmt.Errorf("monthly energy output cannot be negative, got: %.2f", req.MonthlyEnergyOutput)
	}
	return nil
}

package services

import (
	"context"
	"fmt"
	"math"

	"stratos-power-backend/internal/models"
)

// ForecastService defines the interface for energy forecasting
type ForecastService interface {
	GenerateSolarForecast(ctx context.Context, req ForecastRequest) ([]models.MonthlyForecast, error)
	GenerateWindForecast(ctx context.Context, req ForecastRequest) ([]models.MonthlyForecast, error)
	GenerateCombinedForecast(ctx context.Context, req ForecastRequest) ([]models.MonthlyForecast, error)
}

// ForecastRequest represents the input parameters for forecast generation
type ForecastRequest struct {
	Location          models.Coordinates
	SolarConfig       models.SolarConfig
	WindConfig        models.WindConfig
	BaselineSolarKWh  float64 // Monthly baseline solar output (kWh)
	BaselineWindKWh   float64 // Monthly baseline wind output (kWh)
	UncertaintyFactor *float64
}

// forecastService implements ForecastService
type forecastService struct {
	solarService SolarService
	windService  WindService
}

// NewForecastService creates a new forecast engine service
func NewForecastService(solarService SolarService, windService WindService) ForecastService {
	return &forecastService{
		solarService: solarService,
		windService:  windService,
	}
}

// monthNames contains the names of all 12 months
var monthNames = []string{
	"January", "February", "March", "April", "May", "June",
	"July", "August", "September", "October", "November", "December",
}

// GenerateSolarForecast generates 12-month solar energy forecast with seasonal variations
func (f *forecastService) GenerateSolarForecast(ctx context.Context, req ForecastRequest) ([]models.MonthlyForecast, error) {
	if err := f.validateRequest(req); err != nil {
		return nil, err
	}

	forecast := make([]models.MonthlyForecast, 12)

	// Calculate solar output for each month with seasonal variations
	for month := 1; month <= 12; month++ {
		// Get seasonal variation factor for solar
		seasonalFactor := f.getSolarSeasonalFactor(month, req.Location.Latitude)

		// Calculate monthly output with seasonal adjustment
		monthlyOutput := req.BaselineSolarKWh * seasonalFactor

		forecast[month-1] = models.MonthlyForecast{
			Month:       monthNames[month-1],
			SolarOutput: math.Round(monthlyOutput*100) / 100, // Round to 2 decimal places
			WindOutput:  0,                                   // Not used in solar-only forecast
		}
	}

	return forecast, nil
}

// GenerateWindForecast generates 12-month wind energy forecast with seasonal variations
func (f *forecastService) GenerateWindForecast(ctx context.Context, req ForecastRequest) ([]models.MonthlyForecast, error) {
	if err := f.validateRequest(req); err != nil {
		return nil, err
	}

	forecast := make([]models.MonthlyForecast, 12)

	// Calculate wind output for each month with seasonal variations
	for month := 1; month <= 12; month++ {
		// Get seasonal variation factor for wind
		seasonalFactor := f.getWindSeasonalFactor(month, req.Location.Latitude)

		// Calculate monthly output with seasonal adjustment
		monthlyOutput := req.BaselineWindKWh * seasonalFactor

		forecast[month-1] = models.MonthlyForecast{
			Month:       monthNames[month-1],
			SolarOutput: 0,                                   // Not used in wind-only forecast
			WindOutput:  math.Round(monthlyOutput*100) / 100, // Round to 2 decimal places
		}
	}

	return forecast, nil
}

// GenerateCombinedForecast generates 12-month forecast for both solar and wind energy
// This provides data in both tabular and chart-ready formats
func (f *forecastService) GenerateCombinedForecast(ctx context.Context, req ForecastRequest) ([]models.MonthlyForecast, error) {
	if err := f.validateRequest(req); err != nil {
		return nil, err
	}

	forecast := make([]models.MonthlyForecast, 12)

	// Calculate both solar and wind output for each month
	for month := 1; month <= 12; month++ {
		// Get seasonal variation factors
		solarSeasonalFactor := f.getSolarSeasonalFactor(month, req.Location.Latitude)
		windSeasonalFactor := f.getWindSeasonalFactor(month, req.Location.Latitude)

		// Calculate monthly outputs with seasonal adjustments
		solarOutput := req.BaselineSolarKWh * solarSeasonalFactor
		windOutput := req.BaselineWindKWh * windSeasonalFactor

		forecast[month-1] = models.MonthlyForecast{
			Month:       monthNames[month-1],
			SolarOutput: math.Round(solarOutput*100) / 100, // Round to 2 decimal places
			WindOutput:  math.Round(windOutput*100) / 100,  // Round to 2 decimal places
		}
	}

	return forecast, nil
}

// getSolarSeasonalFactor calculates the seasonal variation factor for solar energy
// Based on sun angle and day length variations throughout the year
func (f *forecastService) getSolarSeasonalFactor(month int, latitude float64) float64 {
	// Normalize latitude to absolute value for calculations
	absLatitude := math.Abs(latitude)

	// Base seasonal pattern (Northern hemisphere)
	// Summer months (Jun-Aug) have higher solar output
	// Winter months (Dec-Feb) have lower solar output
	var baseFactor float64

	switch month {
	case 12, 1, 2: // Winter
		baseFactor = 0.70
	case 3, 11: // Early spring / Late fall
		baseFactor = 0.85
	case 4, 10: // Spring / Fall
		baseFactor = 0.95
	case 5, 9: // Late spring / Early fall
		baseFactor = 1.05
	case 6, 7, 8: // Summer
		baseFactor = 1.15
	default:
		baseFactor = 1.0
	}

	// Reverse seasons for Southern hemisphere
	if latitude < 0 {
		// Shift by 6 months
		reversedMonth := ((month + 5) % 12) + 1
		return f.getSolarSeasonalFactor(reversedMonth, -latitude)
	}

	// Adjust factor based on latitude
	// Higher latitudes have more extreme seasonal variations
	latitudeAdjustment := 1.0 + (absLatitude / 90.0 * 0.3)
	adjustedFactor := 1.0 + (baseFactor-1.0)*latitudeAdjustment

	// Ensure factor stays within reasonable bounds (0.5 to 1.5)
	if adjustedFactor < 0.5 {
		adjustedFactor = 0.5
	}
	if adjustedFactor > 1.5 {
		adjustedFactor = 1.5
	}

	return adjustedFactor
}

// getWindSeasonalFactor calculates the seasonal variation factor for wind energy
// Based on typical wind speed patterns throughout the year
func (f *forecastService) getWindSeasonalFactor(month int, latitude float64) float64 {
	// Normalize latitude to absolute value for calculations
	absLatitude := math.Abs(latitude)

	// Base seasonal pattern (Northern hemisphere)
	// Wind speeds are typically higher in winter and spring
	// Lower in summer
	var baseFactor float64

	switch month {
	case 12, 1, 2: // Winter - highest winds
		baseFactor = 1.15
	case 3, 4: // Spring - high winds
		baseFactor = 1.10
	case 5, 11: // Late spring / Late fall
		baseFactor = 1.05
	case 6, 7, 8: // Summer - lowest winds
		baseFactor = 0.85
	case 9, 10: // Fall - moderate winds
		baseFactor = 1.00
	default:
		baseFactor = 1.0
	}

	// Reverse seasons for Southern hemisphere
	if latitude < 0 {
		// Shift by 6 months
		reversedMonth := ((month + 5) % 12) + 1
		return f.getWindSeasonalFactor(reversedMonth, -latitude)
	}

	// Adjust factor based on latitude
	// Mid-latitudes (30-60°) have more pronounced seasonal wind variations
	latitudeEffect := 1.0
	if absLatitude >= 30 && absLatitude <= 60 {
		// Peak effect at 45° latitude
		latitudeEffect = 1.0 + (1.0-math.Abs(absLatitude-45.0)/15.0)*0.2
	}

	adjustedFactor := 1.0 + (baseFactor-1.0)*latitudeEffect

	// Ensure factor stays within reasonable bounds (0.7 to 1.3)
	if adjustedFactor < 0.7 {
		adjustedFactor = 0.7
	}
	if adjustedFactor > 1.3 {
		adjustedFactor = 1.3
	}

	return adjustedFactor
}

// validateRequest validates the forecast request parameters
func (f *forecastService) validateRequest(req ForecastRequest) error {
	// Validate coordinates
	if req.Location.Latitude < -90 || req.Location.Latitude > 90 {
		return fmt.Errorf("invalid latitude: must be between -90 and 90")
	}
	if req.Location.Longitude < -180 || req.Location.Longitude > 180 {
		return fmt.Errorf("invalid longitude: must be between -180 and 180")
	}

	// Validate baseline values (should be non-negative)
	if req.BaselineSolarKWh < 0 {
		return fmt.Errorf("invalid baseline solar output: must be non-negative")
	}
	if req.BaselineWindKWh < 0 {
		return fmt.Errorf("invalid baseline wind output: must be non-negative")
	}

	// Validate uncertainty factor if provided
	if req.UncertaintyFactor != nil && (*req.UncertaintyFactor < 0.5 || *req.UncertaintyFactor > 1.0) {
		return fmt.Errorf("invalid uncertainty factor: must be between 0.5 and 1.0")
	}

	return nil
}

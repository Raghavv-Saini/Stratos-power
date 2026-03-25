package services

import (
	"context"
	"fmt"
	"math"
	"time"

	"stratos-power-backend/internal/models"
)

// SolarService defines the interface for solar energy calculations
type SolarService interface {
	CalculateSolarEnergy(ctx context.Context, req SolarEnergyRequest) (*SolarEnergyResponse, error)
	GetSolarOptimization(ctx context.Context, location models.Coordinates) (*models.SolarOptimization, error)
}

// SolarEnergyRequest represents the input parameters for solar energy calculation
type SolarEnergyRequest struct {
	Location          models.Coordinates
	Config            models.SolarConfig
	CloudCover        *float64 // Optional: current cloud cover percentage (0-100)
	Month             *int     // Optional: specific month (1-12) for monthly calculation
	UncertaintyFactor *float64 // Optional: override default uncertainty factor (0.85-0.95)
}

// SolarEnergyResponse represents the calculated solar energy output
type SolarEnergyResponse struct {
	Estimate      models.SolarEstimate
	Assumptions   models.SolarCalculationAssumptions
	DataSource    string
	DataTimestamp time.Time
}

// solarService implements SolarService
type solarService struct {
	solarDataService SolarDataService
	weatherService   WeatherService
}

// NewSolarService creates a new solar energy calculation service
func NewSolarService(solarDataService SolarDataService, weatherService WeatherService) SolarService {
	return &solarService{
		solarDataService: solarDataService,
		weatherService:   weatherService,
	}
}

// CalculateSolarEnergy calculates solar energy output using PSH methodology
// Formula: E_daily = PSH × A × η × L (system loss factor)
// Weather adjustment: E_adj = E_daily × (1 - 0.75 × C/100)
// Final output: E_final = E_adj × uncertainty_factor
func (s *solarService) CalculateSolarEnergy(ctx context.Context, req SolarEnergyRequest) (*SolarEnergyResponse, error) {
	// Validate input parameters
	if err := s.validateRequest(req); err != nil {
		return nil, err
	}

	// Apply defaults
	config := s.applyDefaults(req.Config)

	// Get Peak Sun Hours (PSH) from solar data service
	psh, err := s.solarDataService.GetSolarIrradiance(ctx, req.Location)
	if err != nil {
		return nil, fmt.Errorf("failed to get solar irradiance: %w", err)
	}

	// Calculate base daily output: E_daily = PSH × A × η × L
	// η (efficiency) is in percentage, convert to decimal
	efficiencyDecimal := config.Efficiency / 100.0
	dailyOutput := psh * config.PanelArea * efficiencyDecimal * config.SystemLossFactor

	// Get cloud cover for weather adjustment
	cloudCover := 0.0
	if req.CloudCover != nil {
		cloudCover = *req.CloudCover
	} else {
		// Try to get real-time cloud cover
		if cc, err := s.weatherService.GetCloudCover(ctx, req.Location); err == nil {
			cloudCover = cc
		}
		// If weather service fails, continue with 0% cloud cover (no adjustment)
	}

	// Apply weather adjustment for cloud cover: E_adj = E_daily × (1 - 0.75 × C/100)
	// Maximum reduction is 75% (not total loss)
	weatherAdjustedOutput := dailyOutput * (1 - 0.75*cloudCover/100.0)

	// Determine uncertainty factor
	uncertaintyFactor := 0.90 // Default conservative estimate
	if req.UncertaintyFactor != nil {
		uncertaintyFactor = *req.UncertaintyFactor
	}

	// Apply uncertainty factor for conservative estimates
	finalDailyOutput := weatherAdjustedOutput * uncertaintyFactor

	// Calculate monthly output
	daysInMonth := 30 // Default
	if req.Month != nil {
		daysInMonth = getDaysInMonth(*req.Month)
	}
	monthlyOutput := dailyOutput * float64(daysInMonth)
	weatherAdjustedMonthlyOutput := weatherAdjustedOutput * float64(daysInMonth)
	finalMonthlyOutput := finalDailyOutput * float64(daysInMonth)

	// Get optimization suggestions
	optimization, err := s.GetSolarOptimization(ctx, req.Location)
	if err != nil {
		// If optimization fails, provide default values
		optimization = &models.SolarOptimization{
			OptimalTilt:           0,
			OptimalOrientation:    "Unknown",
			ImprovementPercentage: 0,
		}
	}

	// Build response
	response := &SolarEnergyResponse{
		Estimate: models.SolarEstimate{
			Irradiance:            psh,
			DailyOutput:           dailyOutput,
			MonthlyOutput:         monthlyOutput,
			WeatherAdjustedOutput: weatherAdjustedMonthlyOutput,
			FinalOutput:           finalMonthlyOutput,
			SystemLossFactor:      config.SystemLossFactor,
			UncertaintyFactor:     uncertaintyFactor,
			Optimization:          *optimization,
		},
		Assumptions: models.SolarCalculationAssumptions{
			SystemLossFactor:  config.SystemLossFactor,
			UncertaintyFactor: uncertaintyFactor,
			PanelEfficiency:   config.Efficiency,
			PanelArea:         config.PanelArea,
			DataSource:        "NASA POWER",
			DataTimestamp:     time.Now().Format(time.RFC3339),
		},
		DataSource:    "NASA POWER",
		DataTimestamp: time.Now(),
	}

	return response, nil
}

// GetSolarOptimization calculates optimal solar panel configuration
// Optimal tilt angle: θ_optimal = latitude (industry standard for year-round optimization)
// Optimal orientation: South (Northern hemisphere) or North (Southern hemisphere)
func (s *solarService) GetSolarOptimization(ctx context.Context, location models.Coordinates) (*models.SolarOptimization, error) {
	// Calculate optimal tilt angle based on latitude (industry standard: 1.0 × latitude)
	optimalTilt := math.Abs(location.Latitude)

	// Determine optimal orientation based on hemisphere
	optimalOrientation := "South"
	if location.Latitude < 0 {
		optimalOrientation = "North"
	}

	// Calculate improvement percentage (simplified estimate)
	// Optimal configuration typically provides 10-20% improvement
	// This is a simplified calculation; real improvement depends on current configuration
	improvementPercentage := 15.0

	return &models.SolarOptimization{
		OptimalTilt:           math.Round(optimalTilt*100) / 100, // Round to 2 decimal places
		OptimalOrientation:    optimalOrientation,
		ImprovementPercentage: improvementPercentage,
	}, nil
}

// validateRequest validates the solar energy calculation request
func (s *solarService) validateRequest(req SolarEnergyRequest) error {
	// Validate coordinates
	if req.Location.Latitude < -90 || req.Location.Latitude > 90 {
		return fmt.Errorf("invalid latitude: must be between -90 and 90")
	}
	if req.Location.Longitude < -180 || req.Location.Longitude > 180 {
		return fmt.Errorf("invalid longitude: must be between -180 and 180")
	}

	// Validate panel area
	if req.Config.PanelArea < 0 {
		return fmt.Errorf("invalid panel area: must be positive")
	}

	// Validate efficiency
	if req.Config.Efficiency < 0 || req.Config.Efficiency > 100 {
		return fmt.Errorf("invalid panel efficiency: must be between 0 and 100")
	}

	// Validate system loss factor if provided
	if req.Config.SystemLossFactor != 0 && (req.Config.SystemLossFactor < 0.5 || req.Config.SystemLossFactor > 1.0) {
		return fmt.Errorf("invalid system loss factor: must be between 0.5 and 1.0")
	}

	// Validate cloud cover if provided
	if req.CloudCover != nil && (*req.CloudCover < 0 || *req.CloudCover > 100) {
		return fmt.Errorf("invalid cloud cover: must be between 0 and 100")
	}

	// Validate month if provided
	if req.Month != nil && (*req.Month < 1 || *req.Month > 12) {
		return fmt.Errorf("invalid month: must be between 1 and 12")
	}

	// Validate uncertainty factor if provided
	if req.UncertaintyFactor != nil && (*req.UncertaintyFactor < 0.5 || *req.UncertaintyFactor > 1.0) {
		return fmt.Errorf("invalid uncertainty factor: must be between 0.5 and 1.0")
	}

	return nil
}

// applyDefaults applies default values to solar configuration
func (s *solarService) applyDefaults(config models.SolarConfig) models.SolarConfig {
	result := config

	// Default panel area: 20 m²
	if result.PanelArea == 0 {
		result.PanelArea = 20.0
	}

	// Default efficiency: 18%
	if result.Efficiency == 0 {
		result.Efficiency = 18.0
	}

	// Default system loss factor: 0.75
	if result.SystemLossFactor == 0 {
		result.SystemLossFactor = 0.75
	}

	return result
}

// getDaysInMonth returns the number of days in a given month
func getDaysInMonth(month int) int {
	switch month {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31
	case 4, 6, 9, 11:
		return 30
	case 2:
		return 28 // Simplified: not accounting for leap years
	default:
		return 30
	}
}

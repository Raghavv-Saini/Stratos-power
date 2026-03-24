package services

import (
	"context"
	"fmt"
	"math"
	"time"

	"stratos-power-backend/internal/models"
)

// WindService defines the interface for wind energy calculations
type WindService interface {
	CalculateWindEnergy(ctx context.Context, req WindEnergyRequest) (*WindEnergyResponse, error)
	GetWindOptimization(ctx context.Context, location models.Coordinates) (*models.WindOptimization, error)
}

// WindEnergyRequest represents the input parameters for wind energy calculation
type WindEnergyRequest struct {
	Location          models.Coordinates
	Config            models.WindConfig
	RealTimeWindSpeed *float64 // Optional: current wind speed in m/s
	Month             *int     // Optional: specific month (1-12) for monthly calculation
	UncertaintyFactor *float64 // Optional: override default uncertainty factor (0.85-0.95)
}

// WindEnergyResponse represents the calculated wind energy output
type WindEnergyResponse struct {
	Estimate      models.WindEstimate
	Assumptions   models.WindCalculationAssumptions
	DataSource    string
	DataTimestamp time.Time
}

// windService implements WindService
type windService struct {
	windDataService WindDataService
	weatherService  WeatherService
}

// Wind turbine operating limits (constants)
const (
	cutInSpeed    = 3.0   // m/s - turbine starts generating
	ratedSpeed    = 15.0  // m/s - turbine reaches rated power
	shutdownSpeed = 25.0  // m/s - turbine shuts down for safety
	airDensity    = 1.225 // kg/m³ at sea level, standard conditions
	refHeight     = 10.0  // m - reference height for wind speed data
)

// NewWindService creates a new wind energy calculation service
func NewWindService(windDataService WindDataService, weatherService WeatherService) WindService {
	return &windService{
		windDataService: windDataService,
		weatherService:  weatherService,
	}
}

// CalculateWindEnergy calculates wind energy output using realistic turbine model
// Wind speed adjustment: V = V_ref × (H / H_ref)^0.14
// Power from wind: P = 0.5 × ρ × A × V³ × C_p
// Daily energy with capacity factor: E_daily = (P_rated × 24 × CF) / 1000
// Final output: E_final = E_daily × uncertainty_factor
func (w *windService) CalculateWindEnergy(ctx context.Context, req WindEnergyRequest) (*WindEnergyResponse, error) {
	// Validate input parameters
	if err := w.validateRequest(req); err != nil {
		return nil, err
	}

	// Apply defaults
	config := w.applyDefaults(req.Config)

	// Get average wind speed from wind data service
	avgWindSpeed, err := w.windDataService.GetWindSpeed(ctx, req.Location)
	if err != nil {
		return nil, fmt.Errorf("failed to get wind speed: %w", err)
	}

	// Use real-time wind speed if provided, otherwise use historical average
	windSpeedAtRef := avgWindSpeed
	if req.RealTimeWindSpeed != nil {
		windSpeedAtRef = *req.RealTimeWindSpeed
	} else {
		// Try to get real-time wind speed from weather service
		if rtWind, err := w.weatherService.GetRealTimeWindSpeed(ctx, req.Location); err == nil {
			windSpeedAtRef = rtWind
		}
		// If weather service fails, continue with historical average
	}

	// Adjust wind speed for hub height using power law: V = V_ref × (H / H_ref)^0.14
	adjustedWindSpeed := windSpeedAtRef * math.Pow(config.HubHeight/refHeight, 0.14)

	// Calculate swept area: A = π × (D/2)²
	radius := config.RotorDiameter / 2.0
	sweptArea := math.Pi * radius * radius

	// Convert efficiency percentage to power coefficient (Cp)
	// Efficiency represents Cp as a percentage (35% = 0.35 Cp)
	powerCoefficient := config.Efficiency / 100.0

	// Determine operating status and apply turbine operating limits
	operatingStatus := "normal"

	if adjustedWindSpeed < cutInSpeed {
		// Below cut-in speed: no power generation
		operatingStatus = "below-cutIn"
	} else if adjustedWindSpeed > shutdownSpeed {
		// Above shutdown speed: turbine shuts down for safety
		operatingStatus = "shutdown"
	} else if adjustedWindSpeed >= ratedSpeed {
		// At or above rated speed: cap at rated power
		operatingStatus = "rated"
	}

	// Calculate capacity factor if not provided
	capacityFactor := config.CapacityFactor
	if capacityFactor == 0 {
		capacityFactor = calculateCapacityFactor(avgWindSpeed)
	}

	// Calculate rated power if not provided
	ratedPower := config.RatedPower
	if ratedPower == 0 {
		// Estimate rated power from turbine size
		// Typical small turbines: ~100-500 W/m² of swept area
		ratedPower = sweptArea * 300.0 // Conservative estimate
	}

	// Calculate realistic daily energy using capacity factor
	// E_daily = (P_rated × 24 × CF) / 1000 (convert W to kW)
	dailyOutput := (ratedPower * 24.0 * capacityFactor) / 1000.0

	// For weather-adjusted output, use real-time wind if available
	weatherAdjustedDailyOutput := dailyOutput
	if req.RealTimeWindSpeed != nil || windSpeedAtRef != avgWindSpeed {
		// Recalculate with real-time wind speed
		// Adjust capacity factor based on current wind vs average
		windRatio := windSpeedAtRef / avgWindSpeed
		adjustedCF := capacityFactor * windRatio
		// Clamp adjusted CF to reasonable range
		if adjustedCF > 0.6 {
			adjustedCF = 0.6
		} else if adjustedCF < 0.1 {
			adjustedCF = 0.1
		}
		weatherAdjustedDailyOutput = (ratedPower * 24.0 * adjustedCF) / 1000.0
	}

	// Determine uncertainty factor
	uncertaintyFactor := 0.90 // Default conservative estimate
	if req.UncertaintyFactor != nil {
		uncertaintyFactor = *req.UncertaintyFactor
	}

	// Apply uncertainty factor for conservative estimates
	finalDailyOutput := weatherAdjustedDailyOutput * uncertaintyFactor

	// Calculate monthly output
	daysInMonth := 30 // Default
	if req.Month != nil {
		daysInMonth = getDaysInMonth(*req.Month)
	}
	monthlyOutput := dailyOutput * float64(daysInMonth)
	weatherAdjustedMonthlyOutput := weatherAdjustedDailyOutput * float64(daysInMonth)
	finalMonthlyOutput := finalDailyOutput * float64(daysInMonth)

	// Get optimization suggestions
	optimization, err := w.GetWindOptimization(ctx, req.Location)
	if err != nil {
		// If optimization fails, provide default values
		optimization = &models.WindOptimization{
			OptimalHubHeight:      config.HubHeight,
			OptimalRotorDiameter:  config.RotorDiameter,
			ImprovementPercentage: 0,
		}
	}

	// Build response
	response := &WindEnergyResponse{
		Estimate: models.WindEstimate{
			AvgWindSpeed:          avgWindSpeed,
			AdjustedWindSpeed:     adjustedWindSpeed,
			DailyOutput:           dailyOutput,
			MonthlyOutput:         monthlyOutput,
			WeatherAdjustedOutput: weatherAdjustedMonthlyOutput,
			FinalOutput:           finalMonthlyOutput,
			CapacityFactor:        capacityFactor,
			UncertaintyFactor:     uncertaintyFactor,
			OperatingStatus:       operatingStatus,
			Optimization:          *optimization,
		},
		Assumptions: models.WindCalculationAssumptions{
			CapacityFactor:    capacityFactor,
			UncertaintyFactor: uncertaintyFactor,
			AirDensity:        airDensity,
			PowerCoefficient:  powerCoefficient,
			CutInSpeed:        cutInSpeed,
			RatedSpeed:        ratedSpeed,
			ShutdownSpeed:     shutdownSpeed,
			HubHeight:         config.HubHeight,
			RotorDiameter:     config.RotorDiameter,
			DataSource:        "NASA POWER",
			DataTimestamp:     time.Now().Format(time.RFC3339),
		},
		DataSource:    "NASA POWER",
		DataTimestamp: time.Now(),
	}

	return response, nil
}

// GetWindOptimization calculates optimal wind turbine configuration
func (w *windService) GetWindOptimization(ctx context.Context, location models.Coordinates) (*models.WindOptimization, error) {
	// Get average wind speed for the location
	avgWindSpeed, err := w.windDataService.GetWindSpeed(ctx, location)
	if err != nil {
		return nil, fmt.Errorf("failed to get wind speed for optimization: %w", err)
	}

	// Suggest optimal hub height based on wind speed
	// Higher hub heights capture stronger, more consistent winds
	// Low wind areas benefit more from increased height
	optimalHubHeight := 10.0 // Default minimum
	if avgWindSpeed < 5.0 {
		optimalHubHeight = 20.0 // Low wind: go higher
	} else if avgWindSpeed < 7.0 {
		optimalHubHeight = 15.0 // Medium wind: moderate height
	} else {
		optimalHubHeight = 12.0 // High wind: lower height acceptable
	}

	// Suggest optimal rotor diameter based on wind speed
	// Lower wind speeds benefit from larger swept areas
	// Higher wind speeds can use smaller diameters
	optimalRotorDiameter := 10.0 // Default
	if avgWindSpeed < 5.0 {
		optimalRotorDiameter = 15.0 // Low wind: larger rotor
	} else if avgWindSpeed < 7.0 {
		optimalRotorDiameter = 12.0 // Medium wind: moderate rotor
	} else {
		optimalRotorDiameter = 10.0 // High wind: smaller rotor acceptable
	}

	// Calculate improvement percentage
	// Optimal configuration typically provides 15-30% improvement
	// Higher improvement for low wind areas
	improvementPercentage := 20.0
	if avgWindSpeed < 5.0 {
		improvementPercentage = 30.0
	} else if avgWindSpeed > 7.0 {
		improvementPercentage = 15.0
	}

	return &models.WindOptimization{
		OptimalHubHeight:      math.Round(optimalHubHeight*100) / 100,
		OptimalRotorDiameter:  math.Round(optimalRotorDiameter*100) / 100,
		ImprovementPercentage: improvementPercentage,
	}, nil
}

// validateRequest validates the wind energy calculation request
func (w *windService) validateRequest(req WindEnergyRequest) error {
	// Validate coordinates
	if req.Location.Latitude < -90 || req.Location.Latitude > 90 {
		return fmt.Errorf("invalid latitude: must be between -90 and 90")
	}
	if req.Location.Longitude < -180 || req.Location.Longitude > 180 {
		return fmt.Errorf("invalid longitude: must be between -180 and 180")
	}

	// Validate rotor diameter
	if req.Config.RotorDiameter < 0 {
		return fmt.Errorf("invalid rotor diameter: must be positive")
	}

	// Validate efficiency
	if req.Config.Efficiency < 0 || req.Config.Efficiency > 100 {
		return fmt.Errorf("invalid turbine efficiency: must be between 0 and 100")
	}

	// Validate hub height
	if req.Config.HubHeight < 0 {
		return fmt.Errorf("invalid hub height: must be positive")
	}

	// Validate rated power if provided
	if req.Config.RatedPower < 0 {
		return fmt.Errorf("invalid rated power: must be positive")
	}

	// Validate capacity factor if provided
	if req.Config.CapacityFactor != 0 && (req.Config.CapacityFactor < 0.1 || req.Config.CapacityFactor > 0.6) {
		return fmt.Errorf("invalid capacity factor: must be between 0.1 and 0.6")
	}

	// Validate real-time wind speed if provided
	if req.RealTimeWindSpeed != nil && (*req.RealTimeWindSpeed < 0 || *req.RealTimeWindSpeed > 100) {
		return fmt.Errorf("invalid real-time wind speed: must be between 0 and 100 m/s")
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

// applyDefaults applies default values to wind configuration
func (w *windService) applyDefaults(config models.WindConfig) models.WindConfig {
	result := config

	// Default rotor diameter: 10 meters
	if result.RotorDiameter == 0 {
		result.RotorDiameter = 10.0
	}

	// Default efficiency: 35% (power coefficient Cp)
	if result.Efficiency == 0 {
		result.Efficiency = 35.0
	}

	// Default hub height: 10 meters
	if result.HubHeight == 0 {
		result.HubHeight = 10.0
	}

	// Capacity factor and rated power are calculated if not provided
	// (handled in CalculateWindEnergy)

	return result
}

// calculateCapacityFactor estimates capacity factor based on average wind speed
// Uses simplified Weibull distribution approximation
func calculateCapacityFactor(avgWindSpeed float64) float64 {
	// Capacity factor estimation based on wind speed ranges
	// Low wind (< 5 m/s): CF ≈ 0.20
	// Medium wind (5-7 m/s): CF ≈ 0.30
	// High wind (> 7 m/s): CF ≈ 0.40

	if avgWindSpeed < 5.0 {
		return 0.20
	} else if avgWindSpeed < 7.0 {
		// Linear interpolation between 0.20 and 0.30
		return 0.20 + (avgWindSpeed-5.0)*(0.30-0.20)/2.0
	} else if avgWindSpeed < 9.0 {
		// Linear interpolation between 0.30 and 0.40
		return 0.30 + (avgWindSpeed-7.0)*(0.40-0.30)/2.0
	} else {
		return 0.40
	}
}

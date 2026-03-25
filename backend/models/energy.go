package models

// SolarConfig represents solar panel configuration parameters
type SolarConfig struct {
	PanelArea        float64 `json:"panel_area"`                   // m²
	Efficiency       float64 `json:"efficiency"`                   // percentage (0-100)
	SystemLossFactor float64 `json:"system_loss_factor,omitempty"` // 0.70-0.80, defaults to 0.75
}

// WindConfig represents wind turbine configuration parameters
type WindConfig struct {
	RotorDiameter  float64 `json:"rotor_diameter"`            // meters
	Efficiency     float64 `json:"efficiency"`                // percentage (0-100)
	HubHeight      float64 `json:"hub_height"`                // meters
	RatedPower     float64 `json:"rated_power,omitempty"`     // Watts
	CapacityFactor float64 `json:"capacity_factor,omitempty"` // 0.2-0.4, calculated if not provided
}

// SolarOptimization represents optimal solar panel configuration recommendations
type SolarOptimization struct {
	OptimalTilt           float64 `json:"optimal_tilt"`           // degrees
	OptimalOrientation    string  `json:"optimal_orientation"`    // compass direction
	ImprovementPercentage float64 `json:"improvement_percentage"` // percentage
}

// WindOptimization represents optimal wind turbine configuration recommendations
type WindOptimization struct {
	OptimalHubHeight      float64 `json:"optimal_hub_height"`     // meters
	OptimalRotorDiameter  float64 `json:"optimal_rotor_diameter"` // meters
	ImprovementPercentage float64 `json:"improvement_percentage"` // percentage
}

// SolarEstimate represents solar energy estimation results
type SolarEstimate struct {
	Irradiance            float64           `json:"irradiance"`              // kWh/m²/day (Peak Sun Hours)
	DailyOutput           float64           `json:"daily_output"`            // kWh
	MonthlyOutput         float64           `json:"monthly_output"`          // kWh
	WeatherAdjustedOutput float64           `json:"weather_adjusted_output"` // kWh (with cloud cover adjustment)
	FinalOutput           float64           `json:"final_output"`            // kWh (with uncertainty factor applied)
	SystemLossFactor      float64           `json:"system_loss_factor"`      // 0.70-0.80
	UncertaintyFactor     float64           `json:"uncertainty_factor"`      // 0.85-0.95
	Optimization          SolarOptimization `json:"optimization"`
}

// WindEstimate represents wind energy estimation results
type WindEstimate struct {
	AvgWindSpeed          float64          `json:"avg_wind_speed"`          // m/s at reference height
	AdjustedWindSpeed     float64          `json:"adjusted_wind_speed"`     // m/s at hub height
	DailyOutput           float64          `json:"daily_output"`            // kWh
	MonthlyOutput         float64          `json:"monthly_output"`          // kWh
	WeatherAdjustedOutput float64          `json:"weather_adjusted_output"` // kWh (using real-time wind if available)
	FinalOutput           float64          `json:"final_output"`            // kWh (with uncertainty factor applied)
	CapacityFactor        float64          `json:"capacity_factor"`         // 0.2-0.4
	UncertaintyFactor     float64          `json:"uncertainty_factor"`      // 0.85-0.95
	OperatingStatus       string           `json:"operating_status"`        // "below-cutIn", "normal", "rated", "shutdown"
	Optimization          WindOptimization `json:"optimization"`
}

// MonthlyForecast represents energy output forecast for a single month
type MonthlyForecast struct {
	Month       string  `json:"month"`        // month name
	SolarOutput float64 `json:"solar_output"` // kWh
	WindOutput  float64 `json:"wind_output"`  // kWh
}

// Recommendation represents renewable energy system recommendation
type Recommendation struct {
	Type      string `json:"type"`      // "solar", "wind", "hybrid", "none"
	Reasoning string `json:"reasoning"` // explanation for the recommendation
}

// ROIAnalysis represents return on investment analysis results
type ROIAnalysis struct {
	PaybackPeriod  float64 `json:"payback_period"`  // years
	MonthlySavings float64 `json:"monthly_savings"` // currency
	AnnualSavings  float64 `json:"annual_savings"`  // currency
}

// SolarCalculationAssumptions represents all assumptions used in solar calculations
type SolarCalculationAssumptions struct {
	SystemLossFactor   float64 `json:"system_loss_factor"`            // 0.70-0.80
	UncertaintyFactor  float64 `json:"uncertainty_factor"`            // 0.85-0.95
	PanelEfficiency    float64 `json:"panel_efficiency"`              // percentage (0-100)
	PanelArea          float64 `json:"panel_area"`                    // m²
	AssumedTilt        float64 `json:"assumed_tilt,omitempty"`        // degrees (if not optimal)
	AssumedOrientation string  `json:"assumed_orientation,omitempty"` // compass direction (if not optimal)
	DataSource         string  `json:"data_source"`                   // e.g., "NREL NSRDB", "NASA POWER"
	DataTimestamp      string  `json:"data_timestamp"`                // ISO 8601 timestamp
}

// WindCalculationAssumptions represents all assumptions used in wind calculations
type WindCalculationAssumptions struct {
	CapacityFactor    float64 `json:"capacity_factor"`    // 0.2-0.4
	UncertaintyFactor float64 `json:"uncertainty_factor"` // 0.85-0.95
	AirDensity        float64 `json:"air_density"`        // kg/m³ (typically 1.225)
	PowerCoefficient  float64 `json:"power_coefficient"`  // Cp (0.35-0.45)
	CutInSpeed        float64 `json:"cut_in_speed"`       // m/s (typically 3)
	RatedSpeed        float64 `json:"rated_speed"`        // m/s (typically 15)
	ShutdownSpeed     float64 `json:"shutdown_speed"`     // m/s (typically 25)
	HubHeight         float64 `json:"hub_height"`         // meters
	RotorDiameter     float64 `json:"rotor_diameter"`     // meters
	DataSource        string  `json:"data_source"`        // e.g., "NREL Wind Toolkit", "NASA POWER"
	DataTimestamp     string  `json:"data_timestamp"`     // ISO 8601 timestamp
}

// DataQualityIndicators represents data quality and source information
type DataQualityIndicators struct {
	SolarDataType        string `json:"solar_data_type"`        // "historical", "real-time", "mixed"
	WindDataType         string `json:"wind_data_type"`         // "historical", "real-time", "mixed"
	SolarConfidenceLevel string `json:"solar_confidence_level"` // "high", "medium", "low"
	WindConfidenceLevel  string `json:"wind_confidence_level"`  // "high", "medium", "low"
	WeatherDataAvailable bool   `json:"weather_data_available"`
	LastUpdated          string `json:"last_updated"` // ISO 8601 timestamp
}

// EnergyEstimate represents complete energy estimation results for a location
type EnergyEstimate struct {
	Location         Location                    `json:"location"`
	Solar            SolarEstimate               `json:"solar"`
	Wind             WindEstimate                `json:"wind"`
	MonthlyForecast  []MonthlyForecast           `json:"monthly_forecast"`
	Recommendation   Recommendation              `json:"recommendation"`
	SolarAssumptions SolarCalculationAssumptions `json:"solar_assumptions"`
	WindAssumptions  WindCalculationAssumptions  `json:"wind_assumptions"`
	DataQuality      DataQualityIndicators       `json:"data_quality"`
}

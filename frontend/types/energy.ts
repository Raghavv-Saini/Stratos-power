// Core location and coordinate types
export interface Coordinates {
  latitude: number;
  longitude: number;
}

export interface Location extends Coordinates {
  name: string;
}

// Solar configuration and estimates
export interface SolarConfig {
  panelArea: number;        // m²
  efficiency: number;       // percentage (0-100), typically 18-22% for modern panels
  systemLossFactor?: number; // 0.70-0.80, defaults to 0.75
}

export interface SolarOptimization {
  optimal_tilt: number;                  // degrees
  optimal_orientation: string;           // compass direction
  improvement_percentage: number;        // percentage
}

export interface SolarEstimate {
  irradiance: number;                    // kWh/m²/day (Peak Sun Hours)
  daily_output: number;                  // kWh
  monthly_output: number;                // kWh
  weather_adjusted_output: number;       // kWh (with cloud cover adjustment)
  final_output: number;                  // kWh (with uncertainty factor applied)
  system_loss_factor: number;            // 0.70-0.80
  uncertainty_factor: number;            // 0.85-0.95
  optimization?: SolarOptimization;
}

// Wind configuration and estimates
export interface WindConfig {
  rotorDiameter: number;    // meters
  efficiency: number;       // percentage (0-100), power coefficient Cp typically 35-45%
  hubHeight: number;        // meters
  ratedPower?: number;      // Watts, rated power of turbine
  capacityFactor?: number;  // 0.2-0.4, defaults based on wind speed
}

export interface WindOptimization {
  optimal_hub_height: number;            // meters
  optimal_rotor_diameter: number;        // meters
  improvement_percentage: number;        // percentage
}

export interface WindEstimate {
  avg_wind_speed: number;                // m/s at reference height
  adjusted_wind_speed: number;           // m/s at hub height
  daily_output: number;                  // kWh
  monthly_output: number;                // kWh
  weather_adjusted_output: number;       // kWh (using real-time wind if available)
  final_output: number;                  // kWh (with uncertainty factor applied)
  capacity_factor: number;               // 0.2-0.4
  uncertainty_factor: number;            // 0.85-0.95
  operating_status: string;              // "below-cutIn", "normal", "rated", "shutdown"
  optimization?: WindOptimization;
}

// Calculation transparency types
export interface SolarCalculationAssumptions {
  system_loss_factor: number;            // 0.70-0.80
  uncertainty_factor: number;            // 0.85-0.95
  panel_efficiency: number;              // percentage (0-100)
  panel_area: number;                    // m²
  assumed_tilt?: number;                 // degrees (if not optimal)
  assumed_orientation?: string;          // compass direction (if not optimal)
  data_source: string;                   // e.g., "NREL NSRDB", "NASA POWER"
  data_timestamp: string;                // ISO 8601 timestamp
}

export interface WindCalculationAssumptions {
  capacity_factor: number;               // 0.2-0.4
  uncertainty_factor: number;            // 0.85-0.95
  air_density: number;                   // kg/m³ (typically 1.225)
  power_coefficient: number;             // Cp (0.35-0.45)
  cut_in_speed: number;                  // m/s (typically 3)
  rated_speed: number;                   // m/s (typically 15)
  shutdown_speed: number;                // m/s (typically 25)
  hub_height: number;                    // meters
  rotor_diameter: number;                // meters
  data_source: string;                   // e.g., "NREL Wind Toolkit", "NASA POWER"
  data_timestamp: string;                // ISO 8601 timestamp
}

export interface DataQualityIndicators {
  solar_data_type: 'historical' | 'real-time' | 'mixed';
  wind_data_type: 'historical' | 'real-time' | 'mixed';
  solar_confidence_level: 'high' | 'medium' | 'low';
  wind_confidence_level: 'high' | 'medium' | 'low';
  weather_data_available: boolean;
  last_updated: string;                  // ISO 8601 timestamp
}

// Combined energy estimate
export interface EnergyEstimate {
  location: Location;
  solar: SolarEstimate;
  wind: WindEstimate;
  monthly_forecast: MonthlyForecast[];
  recommendation: Recommendation;
  solar_assumptions: SolarCalculationAssumptions;
  wind_assumptions: WindCalculationAssumptions;
  data_quality: DataQualityIndicators;
}

// Forecast and recommendations
export interface MonthlyForecast {
  month: string;
  solar_output: number;                  // kWh
  wind_output: number;                   // kWh
}

export interface Recommendation {
  type: 'solar' | 'wind' | 'hybrid' | 'none';
  reasoning: string;
}

// ROI analysis
export interface ROIAnalysis {
  paybackPeriod: number;                 // years
  monthlySavings: number;                // currency
  annualSavings: number;                 // currency
}

// Saved locations
export interface SavedLocation {
  id: string;
  name: string;
  latitude: number;
  longitude: number;
  energyData: EnergyEstimate;
  createdAt: string;
}

// Weather data
export interface WeatherData {
  cloudCover: number;                    // percentage
  currentWindSpeed: number;              // m/s
  temperature: number;                   // celsius
}

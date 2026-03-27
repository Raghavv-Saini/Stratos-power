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
  optimalTilt: number;                   // degrees
  optimalOrientation: string;            // compass direction
  improvementPercentage: number;         // percentage
}

export interface SolarEstimate {
  irradiance: number;                    // kWh/m²/day (Peak Sun Hours)
  dailyOutput: number;                   // kWh
  monthlyOutput: number;                 // kWh
  weatherAdjustedOutput: number;         // kWh (with cloud cover adjustment)
  finalOutput: number;                   // kWh (with uncertainty factor applied)
  systemLossFactor: number;              // 0.70-0.80
  uncertaintyFactor: number;             // 0.85-0.95
  optimization: SolarOptimization;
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
  optimalHubHeight: number;              // meters
  optimalRotorDiameter: number;          // meters
  improvementPercentage: number;         // percentage
}

export interface WindEstimate {
  avgWindSpeed: number;                  // m/s at reference height
  adjustedWindSpeed: number;             // m/s at hub height
  dailyOutput: number;                   // kWh
  monthlyOutput: number;                 // kWh
  weatherAdjustedOutput: number;         // kWh (using real-time wind if available)
  finalOutput: number;                   // kWh (with uncertainty factor applied)
  capacityFactor: number;                // 0.2-0.4
  uncertaintyFactor: number;             // 0.85-0.95
  operatingStatus: string;               // "below-cutIn", "normal", "rated", "shutdown"
  optimization: WindOptimization;
}

// Calculation transparency types
export interface SolarCalculationAssumptions {
  systemLossFactor: number;              // 0.70-0.80
  uncertaintyFactor: number;             // 0.85-0.95
  panelEfficiency: number;               // percentage (0-100)
  panelArea: number;                     // m²
  assumedTilt?: number;                  // degrees (if not optimal)
  assumedOrientation?: string;           // compass direction (if not optimal)
  dataSource: string;                    // e.g., "NREL NSRDB", "NASA POWER"
  dataTimestamp: string;                 // ISO 8601 timestamp
}

export interface WindCalculationAssumptions {
  capacityFactor: number;                // 0.2-0.4
  uncertaintyFactor: number;             // 0.85-0.95
  airDensity: number;                    // kg/m³ (typically 1.225)
  powerCoefficient: number;              // Cp (0.35-0.45)
  cutInSpeed: number;                    // m/s (typically 3)
  ratedSpeed: number;                    // m/s (typically 15)
  shutdownSpeed: number;                 // m/s (typically 25)
  hubHeight: number;                     // meters
  rotorDiameter: number;                 // meters
  dataSource: string;                    // e.g., "NREL Wind Toolkit", "NASA POWER"
  dataTimestamp: string;                 // ISO 8601 timestamp
}

export interface DataQualityIndicators {
  solarDataType: 'historical' | 'real-time' | 'mixed';
  windDataType: 'historical' | 'real-time' | 'mixed';
  solarConfidenceLevel: 'high' | 'medium' | 'low';
  windConfidenceLevel: 'high' | 'medium' | 'low';
  weatherDataAvailable: boolean;
  lastUpdated: string;                   // ISO 8601 timestamp
}

// Combined energy estimate
export interface EnergyEstimate {
  location: Location;
  solar: SolarEstimate;
  wind: WindEstimate;
  monthlyForecast: MonthlyForecast[];
  recommendation: Recommendation;
  solarAssumptions: SolarCalculationAssumptions;
  windAssumptions: WindCalculationAssumptions;
  dataQuality: DataQualityIndicators;
}

// Forecast and recommendations
export interface MonthlyForecast {
  month: string;
  solarOutput: number;                   // kWh
  windOutput: number;                    // kWh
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

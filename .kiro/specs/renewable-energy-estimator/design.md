# Design Document: Stratos Power - Renewable Energy Estimator

## Overview

Stratos Power is a web-based renewable energy estimation platform that helps users evaluate solar and wind energy potential for any geographic location. The system combines real-time weather data, historical climate patterns, and configurable equipment parameters to provide accurate energy output estimates, financial analysis, and optimization recommendations.

The platform follows a client-server architecture with a Next.js frontend for user interaction and visualization, a Go backend API for energy calculations and data processing, and integration with external services (Google Maps API, weather data providers, solar/wind data sources) for location services and environmental data.

**Enhanced Energy Modeling:**

The system uses scientifically accurate models for energy calculations:

- **Solar Energy**: Peak Sun Hours (PSH) methodology with system loss factors (0.70-0.80) accounting for inverter losses, temperature effects, dust, and wiring losses. Weather adjustments use realistic cloud cover impact (max 75% reduction).

- **Wind Energy**: Physics-based turbine model incorporating swept area, air density, wind speed cubed relationship, and power coefficient (Cp). Includes realistic operating limits (cut-in at 3 m/s, rated at 15 m/s, shutdown at 25 m/s) and capacity factors (0.2-0.4) derived from Weibull distribution analysis.

- **Uncertainty Factors**: Conservative adjustment factors (0.85-0.95) applied to final outputs to account for model limitations and real-world variability.

- **Dual Data Sources**: Combines historical datasets (for stable baseline estimates and forecasting) with real-time weather data (for current condition adjustments), providing both planning-oriented and immediate energy potential values.

Key capabilities include:
- Location selection via search or interactive map
- Solar and wind energy estimation with configurable equipment parameters
- Weather-adjusted real-time estimates
- 12-month energy output forecasting with seasonal variations
- ROI and financial analysis
- Equipment optimization recommendations
- Multi-location comparison with visual analytics
- Persistent storage of analyzed locations

## Architecture

### System Components

```mermaid
graph TB
    subgraph "Frontend - Next.js"
        UI[User Interface]
        LocationUI[Location Selector]
        DashboardUI[Visualization Dashboard]
        TransparencyUI[Calculation Transparency]
        CompareUI[Comparison View]
        StateManager[State Management]
    end
    
    subgraph "Backend - Go API"
        APIGateway[API Gateway]
        EnergyService[Energy Calculation Service]
        LocationService[Location Service]
        WeatherService[Weather Integration Service]
        ForecastService[Forecast Engine]
        ROIService[ROI Calculator]
        RecommendationService[Recommendation Engine]
        DataStore[Data Persistence Layer]
    end
    
    subgraph "External Services"
        GoogleMaps[Google Maps API]
        WeatherAPI[Weather Data API]
        SolarData[Solar Irradiance Data]
        WindData[Wind Speed Data]
    end
    
    subgraph "Storage"
        DB[(Database)]
    end
    
    UI --> APIGateway
    LocationUI --> GoogleMaps
    DashboardUI --> TransparencyUI
    APIGateway --> EnergyService
    APIGateway --> LocationService
    APIGateway --> WeatherService
    APIGateway --> ForecastService
    APIGateway --> ROIService
    APIGateway --> RecommendationService
    
    EnergyService --> SolarData
    EnergyService --> WindData
    WeatherService --> WeatherAPI
    LocationService --> GoogleMaps
    
    DataStore --> DB
    LocationService --> DataStore
    EnergyService --> DataStore
```

### Technology Stack

**Frontend:**
- Next.js 14+ (React framework with App Router)
- TypeScript for type safety
- Chart.js or Recharts for data visualization
- Leaflet or Google Maps JavaScript API for map interaction
- Tailwind CSS for styling
- React Query for API state management

**Backend:**
- Go 1.21+ with standard library HTTP server
- Gorilla Mux for routing
- Database driver (PostgreSQL or SQLite)
- HTTP client for external API integration

**Backend Folder Structure:**
```
cmd/
  server/
    main.go                    # Application entry point
internal/
  controllers/                 # HTTP handlers/controllers
    energy_controller.go       # Energy estimation endpoints
    location_controller.go     # Location management endpoints
    roi_controller.go          # ROI calculation endpoints
  routes/                      # Route definitions
    routes.go                  # Route registration and middleware
  models/                      # Data models and structs
    energy.go                  # Energy-related data structures
    location.go                # Location data structures
    weather.go                 # Weather data structures
  services/                    # Business logic layer
    solar_service.go           # Solar energy calculations
    wind_service.go            # Wind energy calculations
    weather_service.go         # Weather API integration
    forecast_service.go        # Forecast generation
    roi_service.go             # ROI calculations
    recommendation_service.go  # Recommendation engine
    location_service.go        # Location persistence
    geocoding_service.go       # Google Maps integration
    solar_data_service.go      # Solar irradiance data
    wind_data_service.go       # Wind speed data
  database/                    # Database operations
    db.go                      # Database connection and setup
    location_repository.go     # Location data access
    cache_repository.go        # API cache data access (optional)
pkg/                           # Public packages (if needed)
```

**External Integrations:**
- Google Maps Geocoding API
- Google Maps JavaScript API
- Weather API (OpenWeatherMap, WeatherAPI.com, or similar)
- Solar irradiance data source (NREL NSRDB, NASA POWER, or similar)
- Wind speed data source (NREL Wind Toolkit, NASA POWER, or similar)

**Storage:**
- PostgreSQL for production (relational data with JSON support)
- SQLite for development/testing

### External API Integrations

**Google Maps Geocoding API:**
- Used for: Converting addresses to coordinates, reverse geocoding
- Rate limits: Handle according to API tier
- Caching: Cache geocoding results for 24 hours

**Weather API (OpenWeatherMap, WeatherAPI.com, or similar):**
- Used for: Real-time cloud cover, current wind speed, temperature
- Update frequency: Every 15-30 minutes
- Caching: Cache weather data for 15 minutes
- Fallback: Use historical averages if real-time data unavailable

**Solar Irradiance Data Sources:**
Primary options (choose based on availability and coverage):
- NREL NSRDB (National Solar Radiation Database) - US coverage
- NASA POWER (Prediction Of Worldwide Energy Resources) - Global coverage
- Solargis - Global coverage with high accuracy
- PVGIS (Photovoltaic Geographical Information System) - European focus

Data characteristics:
- Historical averages (monthly/annual)
- Peak Sun Hours (PSH) values
- Update frequency: Annual or less frequent
- Caching: Cache for 30 days

**Wind Speed Data Sources:**
Primary options:
- NREL Wind Toolkit - US coverage with high temporal resolution
- NASA POWER - Global coverage
- Global Wind Atlas - Worldwide wind resource data
- Local meteorological services

Data characteristics:
- Historical averages at reference heights (typically 10m, 50m, 100m)
- Wind speed distributions (for Weibull parameters)
- Update frequency: Annual or less frequent
- Caching: Cache for 30 days

**Dual Data Source Strategy:**

The system uses both real-time and historical data for validation and accuracy:

1. **Historical Data (Primary for Estimates):**
   - Long-term averages provide stable baseline estimates
   - Used for monthly forecasts and seasonal variations
   - More reliable for planning and ROI calculations

2. **Real-Time Data (Secondary for Adjustments):**
   - Current weather conditions adjust estimates
   - Provides "right now" energy potential
   - Used for weather-adjusted outputs

3. **Validation Approach:**
   - Compare real-time adjusted values against historical baselines
   - Flag significant deviations (>30%) for user awareness
   - Track accuracy over time to improve uncertainty factors
   - Use Weibull distribution for wind capacity factor approximation

4. **Data Quality Indicators:**
   - Display data source and timestamp to users
   - Show confidence levels based on data availability
   - Indicate when using fallback data (historical vs real-time)

### Communication Patterns

- Frontend communicates with backend via RESTful HTTP APIs
- Backend makes HTTP requests to external APIs
- Real-time updates handled via polling (initial implementation) or WebSocket (future enhancement)
- All API responses use JSON format
- Error responses follow standard HTTP status codes with descriptive messages

## Components and Interfaces

### Frontend Components

#### 1. Location Selector Component

**Responsibilities:**
- Render search input for location queries
- Display interactive map for click-based selection
- Show location suggestions from geocoding
- Display selected location details (name, coordinates)
- Handle geocoding and reverse geocoding errors

**Props:**
```typescript
interface LocationSelectorProps {
  onLocationSelected: (location: Location) => void;
  initialLocation?: Location;
}
```

**State:**
- Current search query
- Location suggestions list
- Selected location
- Map center and zoom level
- Loading states
- Error messages

#### 2. Energy Configuration Component

**Responsibilities:**
- Render input forms for solar panel parameters (area, efficiency)
- Render input forms for wind turbine parameters (diameter, efficiency, hub height)
- Validate user inputs
- Provide default values
- Display parameter units and descriptions

**Props:**
```typescript
interface EnergyConfigProps {
  solarConfig: SolarConfig;
  windConfig: WindConfig;
  onSolarConfigChange: (config: SolarConfig) => void;
  onWindConfigChange: (config: WindConfig) => void;
}
```

#### 3. Visualization Dashboard Component

**Responsibilities:**
- Display solar vs wind energy comparison charts
- Render monthly trend charts for both energy types
- Show current energy output estimates
- Display optimization suggestions
- Render ROI metrics and financial analysis
- Provide interactive chart tooltips
- Display calculation assumptions and approximations alongside results
- Show capacity factor (CF), system loss factor, uncertainty factor
- Provide tooltips or info icons explaining each approximation factor
- Display data sources (historical vs real-time) and timestamps

**Props:**
```typescript
interface DashboardProps {
  energyData: EnergyEstimate;
  forecastData: MonthlyForecast[];
  roiData?: ROIAnalysis;
  recommendations: Recommendation[];
}
```

#### 4. Calculation Transparency Component

**Responsibilities:**
- Display all approximations and assumptions used in energy calculations
- Show capacity factor (CF) value used for wind calculations
- Show system loss factor used for solar calculations
- Show uncertainty factors applied to both solar and wind
- Display data sources (historical vs real-time) with timestamps
- Show other assumptions (air density, turbine operating limits, etc.)
- Provide tooltips or expandable sections explaining each factor
- Update dynamically when calculation parameters change

**Props:**
```typescript
interface CalculationTransparencyProps {
  solarAssumptions: SolarCalculationAssumptions;
  windAssumptions: WindCalculationAssumptions;
  dataQuality: DataQualityIndicators;
}
```

**State:**
- Expanded/collapsed state for detailed explanations
- Tooltip visibility states

#### 5. Location Comparison Component

**Responsibilities:**
- Display side-by-side comparison of multiple locations
- Render comparison charts for each location
- Highlight best performing location
- Allow location selection/deselection
- Support up to 5 simultaneous comparisons

**Props:**
```typescript
interface ComparisonProps {
  locations: SavedLocation[];
  onRemoveLocation: (id: string) => void;
}
```

#### 6. Saved Locations Component

**Responsibilities:**
- Display list of saved locations
- Provide save/delete actions
- Show summary metrics for each location
- Enable selection for comparison

**Props:**
```typescript
interface SavedLocationsProps {
  locations: SavedLocation[];
  onSave: (location: SavedLocation) => void;
  onDelete: (id: string) => void;
  onSelect: (id: string) => void;
}
```

### Backend Services

Services are located in `internal/services/` and contain all business logic for energy calculations, external API integrations, and data processing.

#### 1. Solar Energy Service (`internal/services/solar_service.go`)

**Responsibilities:**
- Calculate solar energy output based on irradiance, panel area, and efficiency
- Apply system loss factors and uncertainty factors
- Apply weather adjustments (cloud cover)
- Generate solar optimization suggestions

**Interface:**
```go
type SolarService interface {
    CalculateSolarEnergy(ctx context.Context, req SolarEnergyRequest) (*SolarEnergyResponse, error)
    GetSolarOptimization(ctx context.Context, location Coordinates) (*SolarOptimization, error)
}
```

#### 2. Wind Energy Service (`internal/services/wind_service.go`)

**Responsibilities:**
- Calculate wind energy output using turbine model (rotor diameter, efficiency, hub height)
- Adjust wind speed for hub height using power law
- Apply capacity factors and uncertainty factors
- Apply weather adjustments (real-time wind)
- Generate wind optimization suggestions

**Interface:**
```go
type WindService interface {
    CalculateWindEnergy(ctx context.Context, req WindEnergyRequest) (*WindEnergyResponse, error)
    GetWindOptimization(ctx context.Context, location Coordinates) (*WindOptimization, error)
}
```

**Key Algorithms:**

Solar Energy Calculation (Using Peak Sun Hours):
```
Core Formula:
E_daily = PSH × A × η × L

Where:
- E_daily = daily energy output (kWh)
- PSH = Peak Sun Hours (kWh/m²/day) - derived from solar irradiance data
- A = panel area (m²)
- η = panel efficiency (0.18 - 0.22 for modern panels)
- L = system loss factor (0.70 - 0.80)

System Loss Factor includes:
- Inverter loss (~5-10%)
- Temperature loss (~5-15%)
- Dust and soiling losses
- Wiring losses

Weather Adjustment (Cloud Cover):
E_adj = E_daily × (1 - 0.75 × C/100)

Where:
- C = cloud cover percentage (0-100%)
- Maximum reduction capped at 75% (not total loss)

Monthly Output:
E_monthly = E_adj × D

Where:
- D = days in month

Assumptions:
- Fixed tilt panels
- No shading
- Optimal orientation
- PSH derived from historical averages
```

Solar Optimization:
```
Optimal Tilt Angle:
θ_optimal = 0.9 × latitude

Optimal Orientation:
- Northern hemisphere (latitude > 0): "South"
- Southern hemisphere (latitude < 0): "North"
```

Wind Energy Calculation (Realistic Turbine Model):
```
Wind Speed Adjustment for Height:
V = V_ref × (H / H_ref)^0.14

Where:
- V = adjusted wind speed at hub height (m/s)
- V_ref = reference wind speed at reference height (m/s)
- H = hub height (m)
- H_ref = reference height (typically 10m)

Power from Wind:
P = 0.5 × ρ × A × V³ × C_p

Where:
- P = power output (Watts)
- ρ = air density (~1.225 kg/m³ at sea level)
- A = swept area = π × (D/2)² where D is rotor diameter
- V = wind speed (m/s)
- C_p = power coefficient (0.35 - 0.45 for typical turbines)

Realistic Daily Energy (Using Capacity Factor):
E_daily = (P_rated × 24 × CF) / 1000

Where:
- P_rated = rated power of turbine (W)
- CF = capacity factor (accounts for variable wind)
  - Low wind areas: 0.2
  - Medium wind areas: 0.3
  - High wind areas: 0.4

Turbine Operating Limits:
- If V < 3 m/s: P = 0 (below cut-in speed)
- If 3 ≤ V ≤ 15 m/s: normal operation using power formula
- If V > 15 m/s: cap at rated power
- If V > 25 m/s: shutdown for safety

Monthly Output:
E_monthly = E_daily × D

Where:
- D = days in month

Capacity Factor Approximation (Weibull Distribution):
CF can be estimated using Weibull distribution parameters (k, c) 
derived from wind speed data to better model variable wind conditions.

Assumptions:
- Air density = 1.225 kg/m³ (sea level, standard conditions)
- Terrain effects not modeled (urban turbulence ignored)
- Wind speed varies continuously (hence CF is critical)
```

Wind Optimization:
```
Optimal Hub Height:
- Based on wind speed gradient and power law
- Higher hub heights capture stronger, more consistent winds
- Typical range: 10-30m for small turbines, 50-100m for large turbines

Optimal Rotor Diameter:
- Based on average wind speed
- Lower wind speeds benefit from larger swept areas
- Higher wind speeds can use smaller diameters
```

Final Uncertainty Adjustment (Both Solar and Wind):
```
E_final = E × U

Where:
- U = uncertainty factor (0.85 - 0.95)
- Accounts for model limitations, data uncertainty, and real-world variability

This conservative adjustment provides more realistic estimates.
```

#### 3. Weather Integration Service (`internal/services/weather_service.go`)

**Responsibilities:**
- Fetch current cloud cover data
- Fetch real-time wind speed data
- Cache weather data to minimize API calls
- Handle API failures gracefully
- Apply weather adjustments to energy estimates

**Interface:**
```go
type WeatherService interface {
    GetCurrentWeather(ctx context.Context, coords Coordinates) (*WeatherData, error)
    GetCloudCover(ctx context.Context, coords Coordinates) (float64, error)
    GetRealTimeWindSpeed(ctx context.Context, coords Coordinates) (float64, error)
}
```

**Weather Adjustment Algorithm:**
```
// Cloud cover adjustment (maximum 75% reduction, not total loss)
adjusted_solar = base_solar * (1 - 0.75 * cloud_cover_percentage / 100)

// Where cloud_cover_percentage ranges from 0 to 100
// 0% cloud cover: no reduction (multiplier = 1.0)
// 100% cloud cover: 75% reduction (multiplier = 0.25)
```

#### 4. Forecast Engine Service (`internal/services/forecast_service.go`)

**Responsibilities:**
- Generate 12-month energy output forecasts
- Account for seasonal variations in solar irradiance
- Account for seasonal variations in wind speed
- Provide both tabular and chart-ready data formats

**Interface:**
```go
type ForecastService interface {
    GenerateSolarForecast(ctx context.Context, req ForecastRequest) ([]MonthlyForecast, error)
    GenerateWindForecast(ctx context.Context, req ForecastRequest) ([]MonthlyForecast, error)
}
```

**Weibull Distribution for Wind Capacity Factor:**

The capacity factor for wind turbines can be more accurately estimated using the Weibull distribution, which models wind speed variability:

```
Weibull PDF: f(v) = (k/c) × (v/c)^(k-1) × exp(-(v/c)^k)

Where:
- k = shape parameter (typically 1.5-3.0, higher = more consistent wind)
- c = scale parameter (related to mean wind speed)
- v = wind speed

Capacity Factor Approximation:
CF = ∫[v_cut-in to v_rated] P(v)/P_rated × f(v) dv

Where:
- v_cut-in = 3 m/s (turbine starts)
- v_rated = 15 m/s (rated power reached)
- P(v) = power at wind speed v
- P_rated = rated power of turbine

Simplified estimation:
- Low wind (avg < 5 m/s): CF ≈ 0.20
- Medium wind (5-7 m/s): CF ≈ 0.30
- High wind (> 7 m/s): CF ≈ 0.40

For more accuracy, derive k and c from historical wind data and integrate numerically.
```

#### 5. ROI Calculator Service (`internal/services/roi_service.go`)

**Responsibilities:**
- Calculate payback period based on installation cost and energy savings
- Compute monthly and annual savings
- Validate input parameters
- Format financial metrics with proper precision

**Interface:**
```go
type ROIService interface {
    CalculateROI(ctx context.Context, req ROIRequest) (*ROIAnalysis, error)
}
```

**ROI Calculation Algorithm:**
```
annual_energy_output = monthly_output * 12
annual_savings = annual_energy_output * electricity_rate
payback_period = installation_cost / annual_savings
monthly_savings = annual_savings / 12
```

#### 6. Recommendation Engine Service (`internal/services/recommendation_service.go`)

**Responsibilities:**
- Evaluate solar viability based on irradiance thresholds
- Evaluate wind viability based on wind speed thresholds
- Generate recommendations (solar-only, wind-only, hybrid, or none)
- Provide reasoning for recommendations

**Interface:**
```go
type RecommendationService interface {
    GenerateRecommendation(ctx context.Context, energyData EnergyEstimate) (*Recommendation, error)
}
```

**Recommendation Logic:**
```
solar_viable = solar_irradiance > 4.5 kWh/m²/day
wind_viable = avg_wind_speed > 6 m/s

if solar_viable AND wind_viable:
    recommend "Hybrid System"
else if solar_viable:
    recommend "Solar Only"
else if wind_viable:
    recommend "Wind Only"
else:
    recommend "Not Recommended"
```

#### 7. Location Service (`internal/services/location_service.go`)

**Responsibilities:**
- Save location data with energy estimates
- Retrieve saved locations for a user
- Delete saved locations
- Assign unique identifiers
- Coordinate with database layer for persistence

**Interface:**
```go
type LocationService interface {
    SaveLocation(ctx context.Context, location SavedLocation) (string, error)
    GetLocations(ctx context.Context, userID string) ([]SavedLocation, error)
    DeleteLocation(ctx context.Context, locationID string) error
    GetLocationByID(ctx context.Context, locationID string) (*SavedLocation, error)
}
```

#### 8. Geocoding Service (`internal/services/geocoding_service.go`)

**Responsibilities:**
- Forward geocoding (address to coordinates)
- Reverse geocoding (coordinates to address)
- Cache geocoding results
- Handle Google Maps API integration

**Interface:**
```go
type GeocodingService interface {
    Geocode(ctx context.Context, address string) (*Location, error)
    ReverseGeocode(ctx context.Context, coords Coordinates) (*Location, error)
}
```

#### 9. Solar Data Service (`internal/services/solar_data_service.go`)

**Responsibilities:**
- Fetch solar irradiance data from external APIs
- Cache historical solar data
- Handle API failures with retry logic

**Interface:**
```go
type SolarDataService interface {
    GetSolarIrradiance(ctx context.Context, coords Coordinates) (float64, error)
}
```

#### 10. Wind Data Service (`internal/services/wind_data_service.go`)

**Responsibilities:**
- Fetch wind speed data from external APIs
- Fetch Weibull distribution parameters if available
- Cache historical wind data
- Handle API failures with retry logic

**Interface:**
```go
type WindDataService interface {
    GetWindSpeed(ctx context.Context, coords Coordinates) (float64, error)
    GetWeibullParameters(ctx context.Context, coords Coordinates) (*WeibullParams, error)
}
```

### Backend Controllers

Controllers are located in `internal/controllers/` and handle HTTP request/response logic.

#### 1. Energy Controller (`internal/controllers/energy_controller.go`)

**Responsibilities:**
- Handle GET /api/energy endpoint
- Parse and validate query parameters
- Coordinate between solar, wind, forecast, and recommendation services
- Assemble complete energy estimate response

#### 2. Location Controller (`internal/controllers/location_controller.go`)

**Responsibilities:**
- Handle POST /api/locations endpoint (save location)
- Handle GET /api/locations endpoint (list locations)
- Handle DELETE /api/locations/:id endpoint (delete location)
- Parse request bodies and URL parameters

#### 3. ROI Controller (`internal/controllers/roi_controller.go`)

**Responsibilities:**
- Handle POST /api/roi endpoint
- Parse and validate ROI calculation parameters
- Call ROI service and return results

### Backend Routes

Routes are defined in `internal/routes/routes.go` and register all HTTP endpoints with their corresponding controllers.

**Responsibilities:**
- Register all API endpoints
- Apply middleware (CORS, logging, authentication if needed)
- Configure router with Gorilla Mux

### Backend Database Layer

Database operations are located in `internal/database/`.

#### Database Connection (`internal/database/db.go`)

**Responsibilities:**
- Initialize database connection
- Handle connection pooling
- Provide database instance to repositories

#### Location Repository (`internal/database/location_repository.go`)

**Responsibilities:**
- CRUD operations for saved_locations table
- Query locations by ID or user
- Handle JSONB storage for energy data

#### Cache Repository (`internal/database/cache_repository.go`)

**Responsibilities:**
- Store and retrieve cached API responses
- Expire old cache entries
- Manage api_cache table

### API Endpoints

#### GET /api/energy

**Description:** Retrieve energy estimates for a location

**Query Parameters:**
- `lat` (required): Latitude (-90 to 90)
- `lng` (required): Longitude (-180 to 180)
- `solar_area` (optional): Solar panel area in m² (default: 20)
- `solar_efficiency` (optional): Solar panel efficiency 0-100% (default: 18)
- `solar_loss_factor` (optional): System loss factor 0.70-0.80 (default: 0.75)
- `wind_diameter` (optional): Wind turbine rotor diameter in meters (default: 10)
- `wind_efficiency` (optional): Wind turbine efficiency 0-100% (default: 35)
- `wind_height` (optional): Wind turbine hub height in meters (default: 10)
- `wind_rated_power` (optional): Turbine rated power in Watts (calculated if not provided)
- `wind_capacity_factor` (optional): Capacity factor 0.2-0.4 (calculated if not provided)

**Response (200 OK):**
```json
{
  "location": {
    "latitude": 37.7749,
    "longitude": -122.4194,
    "name": "San Francisco, CA"
  },
  "solar": {
    "irradiance": 5.2,
    "daily_output": 18.72,
    "monthly_output": 561.6,
    "weather_adjusted_output": 450.0,
    "final_output": 405.0,
    "system_loss_factor": 0.75,
    "uncertainty_factor": 0.90,
    "optimization": {
      "optimal_tilt": 34,
      "optimal_orientation": "South",
      "improvement_percentage": 15.5
    }
  },
  "wind": {
    "avg_wind_speed": 7.2,
    "adjusted_wind_speed": 7.8,
    "daily_output": 12.5,
    "monthly_output": 375.0,
    "weather_adjusted_output": 380.0,
    "final_output": 342.0,
    "capacity_factor": 0.35,
    "uncertainty_factor": 0.90,
    "operating_status": "normal",
    "optimization": {
      "optimal_hub_height": 15,
      "optimal_rotor_diameter": 12,
      "improvement_percentage": 22.0
    }
  },
  "monthly_forecast": [
    {
      "month": "January",
      "solar_output": 450.0,
      "wind_output": 420.0
    }
  ],
  "recommendation": {
    "type": "hybrid",
    "reasoning": "Both solar and wind resources are viable at this location"
  },
  "solar_assumptions": {
    "system_loss_factor": 0.75,
    "uncertainty_factor": 0.90,
    "panel_efficiency": 18.0,
    "panel_area": 20.0,
    "data_source": "NREL NSRDB",
    "data_timestamp": "2024-01-15T10:30:00Z"
  },
  "wind_assumptions": {
    "capacity_factor": 0.35,
    "uncertainty_factor": 0.90,
    "air_density": 1.225,
    "power_coefficient": 0.40,
    "cut_in_speed": 3.0,
    "rated_speed": 15.0,
    "shutdown_speed": 25.0,
    "hub_height": 10.0,
    "rotor_diameter": 10.0,
    "data_source": "NREL Wind Toolkit",
    "data_timestamp": "2024-01-15T10:30:00Z"
  },
  "data_quality": {
    "solar_data_type": "historical",
    "wind_data_type": "mixed",
    "solar_confidence_level": "high",
    "wind_confidence_level": "medium",
    "weather_data_available": true,
    "last_updated": "2024-01-15T10:30:00Z"
  }
}
```

**Error Response (400 Bad Request):**
```json
{
  "error": "Invalid latitude: must be between -90 and 90"
}
```

#### POST /api/locations

**Description:** Save a location with energy data

**Request Body:**
```json
{
  "name": "San Francisco Office",
  "latitude": 37.7749,
  "longitude": -122.4194,
  "energy_data": { /* EnergyEstimate object */ }
}
```

**Response (201 Created):**
```json
{
  "id": "uuid-string",
  "message": "Location saved successfully"
}
```

#### GET /api/locations

**Description:** Retrieve all saved locations

**Response (200 OK):**
```json
{
  "locations": [
    {
      "id": "uuid-1",
      "name": "San Francisco Office",
      "latitude": 37.7749,
      "longitude": -122.4194,
      "energy_data": { /* EnergyEstimate object */ },
      "created_at": "2024-01-15T10:30:00Z"
    }
  ]
}
```

#### DELETE /api/locations/:id

**Description:** Delete a saved location

**Response (200 OK):**
```json
{
  "message": "Location deleted successfully"
}
```

#### POST /api/roi

**Description:** Calculate ROI metrics

**Request Body:**
```json
{
  "monthly_energy_output": 500.0,
  "installation_cost": 15000.0,
  "electricity_rate": 0.12
}
```

**Response (200 OK):**
```json
{
  "payback_period": 8.33,
  "monthly_savings": 60.00,
  "annual_savings": 720.00
}
```

## Data Models

Data models are defined in `internal/models/` and shared across the backend application.

### Frontend TypeScript Models

```typescript
interface Coordinates {
  latitude: number;
  longitude: number;
}

interface Location extends Coordinates {
  name: string;
}

interface SolarConfig {
  panelArea: number;        // m²
  efficiency: number;       // percentage (0-100), typically 18-22% for modern panels
  systemLossFactor?: number; // 0.70-0.80, defaults to 0.75
}

interface WindConfig {
  rotorDiameter: number;    // meters
  efficiency: number;       // percentage (0-100), power coefficient Cp typically 35-45%
  hubHeight: number;        // meters
  ratedPower?: number;      // Watts, rated power of turbine
  capacityFactor?: number;  // 0.2-0.4, defaults based on wind speed
}

interface SolarEstimate {
  irradiance: number;                    // kWh/m²/day (Peak Sun Hours)
  dailyOutput: number;                   // kWh
  monthlyOutput: number;                 // kWh
  weatherAdjustedOutput: number;         // kWh (with cloud cover adjustment)
  finalOutput: number;                   // kWh (with uncertainty factor applied)
  systemLossFactor: number;              // 0.70-0.80
  uncertaintyFactor: number;             // 0.85-0.95
  optimization: SolarOptimization;
}

interface SolarOptimization {
  optimalTilt: number;                   // degrees
  optimalOrientation: string;            // compass direction
  improvementPercentage: number;         // percentage
}

interface WindEstimate {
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

interface WindOptimization {
  optimalHubHeight: number;              // meters
  optimalRotorDiameter: number;          // meters
  improvementPercentage: number;         // percentage
}

interface EnergyEstimate {
  location: Location;
  solar: SolarEstimate;
  wind: WindEstimate;
  monthlyForecast: MonthlyForecast[];
  recommendation: Recommendation;
  solarAssumptions: SolarCalculationAssumptions;
  windAssumptions: WindCalculationAssumptions;
  dataQuality: DataQualityIndicators;
}

interface MonthlyForecast {
  month: string;
  solarOutput: number;                   // kWh
  windOutput: number;                    // kWh
}

interface Recommendation {
  type: 'solar' | 'wind' | 'hybrid' | 'none';
  reasoning: string;
}

interface ROIAnalysis {
  paybackPeriod: number;                 // years
  monthlySavings: number;                // currency
  annualSavings: number;                 // currency
}

interface SavedLocation {
  id: string;
  name: string;
  latitude: number;
  longitude: number;
  energyData: EnergyEstimate;
  createdAt: string;
}

interface SolarCalculationAssumptions {
  systemLossFactor: number;              // 0.70-0.80
  uncertaintyFactor: number;             // 0.85-0.95
  panelEfficiency: number;               // percentage (0-100)
  panelArea: number;                     // m²
  assumedTilt?: number;                  // degrees (if not optimal)
  assumedOrientation?: string;           // compass direction (if not optimal)
  dataSource: string;                    // e.g., "NREL NSRDB", "NASA POWER"
  dataTimestamp: string;                 // ISO 8601 timestamp
}

interface WindCalculationAssumptions {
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

interface DataQualityIndicators {
  solarDataType: 'historical' | 'real-time' | 'mixed';
  windDataType: 'historical' | 'real-time' | 'mixed';
  solarConfidenceLevel: 'high' | 'medium' | 'low';
  windConfidenceLevel: 'high' | 'medium' | 'low';
  weatherDataAvailable: boolean;
  lastUpdated: string;                   // ISO 8601 timestamp
}
```

### Backend Go Models

Go models are organized in `internal/models/` by domain:
- `internal/models/energy.go` - Energy-related structures
- `internal/models/location.go` - Location and saved location structures
- `internal/models/weather.go` - Weather data structures

```go
type Coordinates struct {
    Latitude  float64 `json:"latitude"`
    Longitude float64 `json:"longitude"`
}

type Location struct {
    Coordinates
    Name string `json:"name"`
}

type SolarEnergyRequest struct {
    Coordinates
    PanelArea        float64 `json:"panel_area"`
    Efficiency       float64 `json:"efficiency"`
    SystemLossFactor float64 `json:"system_loss_factor,omitempty"` // defaults to 0.75
}

type WindEnergyRequest struct {
    Coordinates
    RotorDiameter  float64 `json:"rotor_diameter"`
    Efficiency     float64 `json:"efficiency"`
    HubHeight      float64 `json:"hub_height"`
    RatedPower     float64 `json:"rated_power,omitempty"`
    CapacityFactor float64 `json:"capacity_factor,omitempty"` // calculated if not provided
}

type SolarOptimization struct {
    OptimalTilt            float64 `json:"optimal_tilt"`
    OptimalOrientation     string  `json:"optimal_orientation"`
    ImprovementPercentage  float64 `json:"improvement_percentage"`
}

type WindOptimization struct {
    OptimalHubHeight       float64 `json:"optimal_hub_height"`
    OptimalRotorDiameter   float64 `json:"optimal_rotor_diameter"`
    ImprovementPercentage  float64 `json:"improvement_percentage"`
}

type SolarEnergyResponse struct {
    Irradiance             float64            `json:"irradiance"`
    DailyOutput            float64            `json:"daily_output"`
    MonthlyOutput          float64            `json:"monthly_output"`
    WeatherAdjustedOutput  float64            `json:"weather_adjusted_output"`
    FinalOutput            float64            `json:"final_output"`
    SystemLossFactor       float64            `json:"system_loss_factor"`
    UncertaintyFactor      float64            `json:"uncertainty_factor"`
    Optimization           SolarOptimization  `json:"optimization"`
}

type WindEnergyResponse struct {
    AvgWindSpeed           float64           `json:"avg_wind_speed"`
    AdjustedWindSpeed      float64           `json:"adjusted_wind_speed"`
    DailyOutput            float64           `json:"daily_output"`
    MonthlyOutput          float64           `json:"monthly_output"`
    WeatherAdjustedOutput  float64           `json:"weather_adjusted_output"`
    FinalOutput            float64           `json:"final_output"`
    CapacityFactor         float64           `json:"capacity_factor"`
    UncertaintyFactor      float64           `json:"uncertainty_factor"`
    OperatingStatus        string            `json:"operating_status"`
    Optimization           WindOptimization  `json:"optimization"`
}

type MonthlyForecast struct {
    Month        string  `json:"month"`
    SolarOutput  float64 `json:"solar_output"`
    WindOutput   float64 `json:"wind_output"`
}

type Recommendation struct {
    Type      string `json:"type"`      // "solar", "wind", "hybrid", "none"
    Reasoning string `json:"reasoning"`
}

type EnergyEstimate struct {
    Location        Location              `json:"location"`
    Solar           SolarEnergyResponse   `json:"solar"`
    Wind            WindEnergyResponse    `json:"wind"`
    MonthlyForecast []MonthlyForecast     `json:"monthly_forecast"`
    Recommendation  Recommendation        `json:"recommendation"`
    SolarAssumptions SolarCalculationAssumptions `json:"solar_assumptions"`
    WindAssumptions  WindCalculationAssumptions  `json:"wind_assumptions"`
    DataQuality      DataQualityIndicators       `json:"data_quality"`
}

type SolarCalculationAssumptions struct {
    SystemLossFactor    float64 `json:"system_loss_factor"`
    UncertaintyFactor   float64 `json:"uncertainty_factor"`
    PanelEfficiency     float64 `json:"panel_efficiency"`
    PanelArea           float64 `json:"panel_area"`
    AssumedTilt         float64 `json:"assumed_tilt,omitempty"`
    AssumedOrientation  string  `json:"assumed_orientation,omitempty"`
    DataSource          string  `json:"data_source"`
    DataTimestamp       string  `json:"data_timestamp"`
}

type WindCalculationAssumptions struct {
    CapacityFactor    float64 `json:"capacity_factor"`
    UncertaintyFactor float64 `json:"uncertainty_factor"`
    AirDensity        float64 `json:"air_density"`
    PowerCoefficient  float64 `json:"power_coefficient"`
    CutInSpeed        float64 `json:"cut_in_speed"`
    RatedSpeed        float64 `json:"rated_speed"`
    ShutdownSpeed     float64 `json:"shutdown_speed"`
    HubHeight         float64 `json:"hub_height"`
    RotorDiameter     float64 `json:"rotor_diameter"`
    DataSource        string  `json:"data_source"`
    DataTimestamp     string  `json:"data_timestamp"`
}

type DataQualityIndicators struct {
    SolarDataType         string `json:"solar_data_type"`          // "historical", "real-time", "mixed"
    WindDataType          string `json:"wind_data_type"`           // "historical", "real-time", "mixed"
    SolarConfidenceLevel  string `json:"solar_confidence_level"`   // "high", "medium", "low"
    WindConfidenceLevel   string `json:"wind_confidence_level"`    // "high", "medium", "low"
    WeatherDataAvailable  bool   `json:"weather_data_available"`
    LastUpdated           string `json:"last_updated"`
}

type ROIRequest struct {
    MonthlyEnergyOutput float64 `json:"monthly_energy_output"`
    InstallationCost    float64 `json:"installation_cost"`
    ElectricityRate     float64 `json:"electricity_rate"`
}

type ROIAnalysis struct {
    PaybackPeriod  float64 `json:"payback_period"`
    MonthlySavings float64 `json:"monthly_savings"`
    AnnualSavings  float64 `json:"annual_savings"`
}

type SavedLocation struct {
    ID          string         `json:"id" db:"id"`
    Name        string         `json:"name" db:"name"`
    Latitude    float64        `json:"latitude" db:"latitude"`
    Longitude   float64        `json:"longitude" db:"longitude"`
    EnergyData  EnergyEstimate `json:"energy_data" db:"energy_data"`
    CreatedAt   time.Time      `json:"created_at" db:"created_at"`
}

type WeatherData struct {
    CloudCover      float64 `json:"cloud_cover"`      // percentage
    CurrentWindSpeed float64 `json:"current_wind_speed"` // m/s
    Temperature     float64 `json:"temperature"`      // celsius
}
```

### Database Schema

**Table: saved_locations**

```sql
CREATE TABLE saved_locations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    latitude DECIMAL(10, 8) NOT NULL,
    longitude DECIMAL(11, 8) NOT NULL,
    energy_data JSONB NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_saved_locations_coords ON saved_locations(latitude, longitude);
CREATE INDEX idx_saved_locations_created ON saved_locations(created_at DESC);
```

The `energy_data` JSONB column stores the complete `EnergyEstimate` object, allowing flexible querying and avoiding complex joins.

**Table: api_cache (optional, for caching external API responses)**

```sql
CREATE TABLE api_cache (
    cache_key VARCHAR(255) PRIMARY KEY,
    cache_value JSONB NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_api_cache_expires ON api_cache(expires_at);
```


## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Location geocoding produces valid coordinates

*For any* valid location name or address input, the geocoding process should return latitude values between -90 and 90, and longitude values between -180 and 180.

**Validates: Requirements 1.2**

### Property 2: Map click coordinates are captured

*For any* valid map click position, the system should capture and return the corresponding latitude and longitude coordinates.

**Validates: Requirements 2.1**

### Property 3: Reverse geocoding attempts location name retrieval

*For any* valid coordinate pair, the reverse geocoding process should attempt to retrieve a location name or return the coordinates if the name cannot be determined.

**Validates: Requirements 2.2, 2.3**

### Property 4: Solar irradiance is retrieved for all locations

*For any* valid location coordinates, the solar estimator should retrieve and return a non-negative solar irradiance value in kWh/m²/day.

**Validates: Requirements 3.1**

### Property 5: Solar calculations use provided parameters

*For any* provided solar panel area and efficiency values, the solar energy calculation should use exactly those values in the output computation, not default values.

**Validates: Requirements 3.2, 3.3**

### Property 6: Solar energy output follows calculation formula

*For any* combination of solar irradiance, panel area, and panel efficiency, the daily energy output should equal: irradiance × area × (efficiency/100), and monthly output should equal daily output × average days per month.

**Validates: Requirements 3.5, 3.6**

### Property 7: Wind speed is retrieved for all locations

*For any* valid location coordinates, the wind estimator should retrieve and return a non-negative wind speed value in m/s.

**Validates: Requirements 4.1**

### Property 8: Wind calculations use provided parameters

*For any* provided turbine rotor diameter, efficiency, and hub height values, the wind energy calculation should use exactly those values in the output computation, not default values.

**Validates: Requirements 4.2, 4.3, 4.4**

### Property 9: Wind speed adjusts with hub height

*For any* hub height greater than the reference height, the adjusted wind speed should be greater than the reference wind speed, following the power law relationship.

**Validates: Requirements 4.4**

### Property 10: Wind energy output follows turbine model

*For any* combination of wind speed, rotor diameter, efficiency, and hub height, the energy output calculation should follow the turbine power model: 0.5 × air_density × swept_area × wind_speed³ × efficiency.

**Validates: Requirements 4.6**

### Property 11: Solar tilt angle is based on latitude

*For any* location latitude, the optimal solar panel tilt angle should be calculated and returned as a value in degrees from horizontal.

**Validates: Requirements 5.1, 5.3**

### Property 12: Solar orientation is based on hemisphere

*For any* location, the optimal solar panel orientation should be "South" for northern hemisphere (latitude > 0) and "North" for southern hemisphere (latitude < 0), returned as a compass direction.

**Validates: Requirements 5.2, 5.4**

### Property 13: Solar optimization improvement is calculated

*For any* location and panel configuration, the system should calculate and return a non-negative improvement percentage when comparing optimal versus suboptimal configurations.

**Validates: Requirements 5.5**

### Property 14: Wind optimization suggests hub height and turbine size

*For any* location with wind speed data, the system should suggest an optimal hub height in meters and an optimal rotor diameter in meters based on the wind patterns.

**Validates: Requirements 6.1, 6.2, 6.3, 6.4**

### Property 15: Wind optimization improvement is calculated

*For any* location and turbine configuration, the system should calculate and return a non-negative improvement percentage when comparing optimal versus default configurations.

**Validates: Requirements 6.5**

### Property 16: Visualization dashboard displays both energy types

*For any* energy estimate data containing both solar and wind outputs, the visualization dashboard should display comparison charts that include data for both energy types.

**Validates: Requirements 7.1, 7.2**

### Property 17: Cloud cover reduces solar output

*For any* cloud cover percentage between 0 and 100, the weather-adjusted solar output should be reduced according to the formula: adjusted = base × (1 - 0.75 × cloud_cover/100), where 0% cloud cover applies no reduction and 100% cloud cover applies 75% reduction (not total loss).

**Validates: Requirements 8.2, 8.3**

### Property 18: Real-time wind speed is used when available

*For any* location where real-time wind speed data is available, the weather-adjusted wind energy calculation should use the real-time value instead of the historical average.

**Validates: Requirements 9.2, 9.3**

### Property 19: Forecast generates 12 months of data

*For any* location, the forecast engine should generate exactly 12 monthly energy output values for both solar and wind energy, with each month having distinct values that reflect seasonal variations.

**Validates: Requirements 10.1, 10.2, 10.3**

### Property 20: Forecast provides multiple output formats

*For any* generated forecast, the system should provide the data in both tabular format (array of monthly values) and chart-ready format (structured for visualization).

**Validates: Requirements 10.4**

### Property 21: ROI payback period calculation

*For any* positive installation cost, positive electricity rate, and positive monthly energy output, the payback period should equal: installation_cost / (monthly_output × 12 × electricity_rate).

**Validates: Requirements 11.1**

### Property 22: ROI savings calculations

*For any* monthly energy output and electricity rate, the monthly savings should equal: monthly_output × electricity_rate, and annual savings should equal: monthly_savings × 12.

**Validates: Requirements 11.2, 11.3**

### Property 23: Financial metrics have two decimal precision

*For any* calculated financial metric (payback period, monthly savings, annual savings), the displayed value should be formatted with exactly two decimal places.

**Validates: Requirements 11.4**

### Property 24: Solar viability classification by threshold

*For any* solar irradiance value, the system should classify solar as highly viable when irradiance > 4.5 kWh/m²/day, and not highly viable otherwise.

**Validates: Requirements 12.1, 12.3**

### Property 25: Wind viability classification by threshold

*For any* wind speed value, the system should classify wind as highly viable when average wind speed > 6 m/s, and not highly viable otherwise.

**Validates: Requirements 12.2, 12.4**

### Property 26: Location persistence round-trip

*For any* location with name, coordinates, and energy data, saving the location and then retrieving it should return an equivalent location object with all the same data fields and values.

**Validates: Requirements 13.2, 17.1, 17.2**

### Property 27: Unique identifiers for saved locations

*For any* two distinct location save operations, the system should assign different unique identifiers to each saved location.

**Validates: Requirements 13.3**

### Property 28: Saved locations are retrievable

*For any* set of saved locations, the system should allow retrieval of the complete list of all saved locations.

**Validates: Requirements 13.4**

### Property 29: Location deletion removes from storage

*For any* saved location, deleting it should result in that location no longer appearing in the list of saved locations.

**Validates: Requirements 13.5**

### Property 30: Comparison view displays complete data

*For any* set of selected locations (up to 5), the comparison view should display solar output, wind output, ROI metrics, monthly trend charts, and solar vs wind comparison charts for each location.

**Validates: Requirements 14.1, 14.2, 14.3, 14.4, 14.5, 14.6**

### Property 31: Best location is highlighted in comparison

*For any* set of compared locations, the system should identify and highlight the location with the highest combined renewable energy potential.

**Validates: Requirements 14.8**

### Property 32: API returns complete energy data

*For any* valid latitude and longitude parameters, the /energy endpoint should return a JSON response containing solar irradiance, wind speed, solar energy output, wind energy output, and monthly breakdown data.

**Validates: Requirements 15.2, 15.3, 15.4, 15.5, 15.6**

### Property 33: API validates coordinate parameters

*For any* request with missing, non-numeric, or out-of-range latitude/longitude parameters, the API should return an HTTP 400 error with a descriptive error message.

**Validates: Requirements 15.7**

### Property 34: Loading indicators during data fetch

*For any* asynchronous data fetch operation in the frontend, a loading indicator should be displayed until the operation completes or fails.

**Validates: Requirements 16.5**

### Property 35: System loss factor is applied to solar calculations

*For any* solar energy calculation, the system loss factor (0.70-0.80) should be applied to account for inverter losses, temperature losses, dust, and wiring losses, reducing the theoretical output accordingly.

**Validates: Requirements 3.5, 3.6**

### Property 36: Uncertainty factor produces conservative estimates

*For any* final energy output calculation (solar or wind), applying the uncertainty factor (0.85-0.95) should produce a value less than or equal to the weather-adjusted output, providing conservative estimates.

**Validates: Requirements 3.7, 4.7**

### Property 37: Wind turbine respects operating limits

*For any* wind speed value, the turbine operating status should be: "below-cutIn" when V < 3 m/s (P=0), "normal" when 3 ≤ V ≤ 15 m/s, "rated" when 15 < V ≤ 25 m/s (capped at rated power), and "shutdown" when V > 25 m/s (P=0).

**Validates: Requirements 4.6**

### Property 38: Capacity factor affects wind output

*For any* wind turbine configuration, the daily energy output should incorporate the capacity factor (0.2-0.4) to account for variable wind conditions, resulting in output = (P_rated × 24 × CF) / 1000.

**Validates: Requirements 4.6**

### Property 39: Solar tilt uses 0.9 latitude factor

*For any* location latitude, the optimal solar panel tilt angle should be calculated as θ_optimal = 0.9 × latitude, not exactly equal to latitude.

**Validates: Requirements 5.1**

### Property 40: Data source and quality indicators are provided

*For any* energy estimate, the system should indicate the data source (historical vs real-time), timestamp, and confidence level to inform users about data quality.

**Validates: Requirements 8.4, 9.4**

### Property 41: Calculation assumptions are displayed with results

*For any* energy estimate, the system should display all key calculation assumptions alongside the results, including capacity factor (CF), system loss factor, uncertainty factor, air density, power coefficient, turbine operating limits, panel efficiency, panel area, data sources, and timestamps.

**Validates: Requirements 7.1, 7.2**

## Error Handling

### Input Validation

**Location Coordinates:**
- Latitude must be between -90 and 90 degrees
- Longitude must be between -180 and 180 degrees
- Invalid coordinates return HTTP 400 with descriptive message

**Solar Panel Parameters:**
- Panel area must be positive (> 0 m²)
- Efficiency must be between 0 and 100 percent
- Invalid values return error message or use defaults

**Wind Turbine Parameters:**
- Rotor diameter must be positive (> 0 meters)
- Efficiency must be between 0 and 100 percent
- Hub height must be positive (> 0 meters)
- Invalid values return error message or use defaults

**ROI Parameters:**
- Installation cost must be positive (> 0)
- Electricity rate must be positive (> 0)
- Monthly energy output must be non-negative (≥ 0)
- Zero or negative installation cost returns error message

### External API Failures

**Geocoding Failures:**
- Display descriptive error message to user
- Allow manual coordinate entry as fallback
- Log error for monitoring

**Reverse Geocoding Failures:**
- Display coordinates without location name
- Continue with analysis using coordinates
- Log error for monitoring

**Weather API Failures:**
- Use unadjusted energy estimates
- Display notice to user that weather adjustment is unavailable
- Log error for monitoring
- Implement retry logic with exponential backoff

**Solar/Wind Data API Failures:**
- Return error to user with retry option
- Cache previous successful responses when possible
- Log error for monitoring
- Implement circuit breaker pattern for repeated failures

### Database Failures

**Save Operation Failures:**
- Display error message to user
- Preserve data in frontend state for retry
- Log error with details
- Implement transaction rollback

**Retrieve Operation Failures:**
- Display error message to user
- Provide retry option
- Log error with details
- Gracefully degrade to empty state

**Delete Operation Failures:**
- Display error message to user
- Maintain UI state until confirmed
- Log error with details
- Provide retry option

### Timeout Handling

**API Request Timeouts:**
- Set timeout of 5 seconds for external API calls
- Set timeout of 10 seconds for complex calculations
- Display timeout error to user with retry option
- Log timeout events for monitoring

### Error Response Format

All API errors follow consistent JSON format:

```json
{
  "error": "Descriptive error message",
  "code": "ERROR_CODE",
  "details": {
    "field": "parameter_name",
    "reason": "specific reason"
  }
}
```

## Testing Strategy

### Overview

The testing strategy employs a dual approach combining unit tests for specific examples and edge cases with property-based tests for universal correctness guarantees. This comprehensive approach ensures both concrete bug detection and general correctness verification.

### Property-Based Testing

**Framework Selection:**
- **Go Backend**: Use `gopter` (Go property testing library)
- **TypeScript Frontend**: Use `fast-check` (property-based testing for JavaScript/TypeScript)

**Configuration:**
- Each property test must run minimum 100 iterations to ensure adequate input coverage
- Use deterministic random seed for reproducibility in CI/CD
- Configure shrinking to find minimal failing examples

**Test Organization:**
- Each correctness property from the design document must be implemented as a property-based test
- Tag each test with a comment referencing the design property
- Tag format: `// Feature: renewable-energy-estimator, Property {number}: {property_text}`

**Example Property Test (Go):**

```go
// Feature: renewable-energy-estimator, Property 6: Solar energy output follows calculation formula
func TestSolarEnergyCalculationProperty(t *testing.T) {
    parameters := gopter.DefaultTestParameters()
    parameters.MinSuccessfulTests = 100
    
    properties := gopter.NewProperties(parameters)
    
    properties.Property("solar output = PSH × area × efficiency × loss_factor", prop.ForAll(
        func(psh, area, efficiency, lossFactor float64) bool {
            // Assume valid ranges
            if psh < 0 || psh > 10 || area <= 0 || efficiency <= 0 || efficiency > 100 {
                return true // Skip invalid inputs
            }
            if lossFactor < 0.70 || lossFactor > 0.80 {
                return true // Skip invalid loss factors
            }
            
            result := CalculateSolarOutput(psh, area, efficiency, lossFactor)
            expected := psh * area * (efficiency / 100) * lossFactor
            
            return math.Abs(result.DailyOutput - expected) < 0.01
        },
        gen.Float64Range(0, 10),      // PSH (Peak Sun Hours)
        gen.Float64Range(1, 100),     // area
        gen.Float64Range(18, 22),     // efficiency (modern panels)
        gen.Float64Range(0.70, 0.80), // system loss factor
    ))
    
    properties.TestingRun(t)
}
```

**Example Property Test (TypeScript):**

```typescript
// Feature: renewable-energy-estimator, Property 26: Location persistence round-trip
describe('Location persistence', () => {
  it('should preserve all data through save and retrieve', () => {
    fc.assert(
      fc.property(
        fc.record({
          name: fc.string(),
          latitude: fc.double({ min: -90, max: 90 }),
          longitude: fc.double({ min: -180, max: 180 }),
          energyData: fc.record({
            solar: fc.double({ min: 0, max: 1000 }),
            wind: fc.double({ min: 0, max: 1000 })
          })
        }),
        async (location) => {
          const id = await saveLocation(location);
          const retrieved = await getLocationById(id);
          
          expect(retrieved.name).toBe(location.name);
          expect(retrieved.latitude).toBeCloseTo(location.latitude);
          expect(retrieved.longitude).toBeCloseTo(location.longitude);
          expect(retrieved.energyData).toEqual(location.energyData);
        }
      ),
      { numRuns: 100 }
    );
  });
});
```

**Example Property Test for Transparency (TypeScript):**

```typescript
// Feature: renewable-energy-estimator, Property 41: Calculation assumptions are displayed with results
describe('Calculation transparency', () => {
  it('should include all key assumptions in energy estimate response', () => {
    fc.assert(
      fc.property(
        fc.record({
          latitude: fc.double({ min: -90, max: 90 }),
          longitude: fc.double({ min: -180, max: 180 }),
          solarArea: fc.double({ min: 1, max: 100 }),
          solarEfficiency: fc.double({ min: 18, max: 22 }),
          windDiameter: fc.double({ min: 5, max: 30 }),
          windEfficiency: fc.double({ min: 35, max: 45 })
        }),
        async (params) => {
          const estimate = await getEnergyEstimate(params);
          
          // Verify solar assumptions are present
          expect(estimate.solarAssumptions).toBeDefined();
          expect(estimate.solarAssumptions.systemLossFactor).toBeGreaterThanOrEqual(0.70);
          expect(estimate.solarAssumptions.systemLossFactor).toBeLessThanOrEqual(0.80);
          expect(estimate.solarAssumptions.uncertaintyFactor).toBeGreaterThanOrEqual(0.85);
          expect(estimate.solarAssumptions.uncertaintyFactor).toBeLessThanOrEqual(0.95);
          expect(estimate.solarAssumptions.dataSource).toBeTruthy();
          expect(estimate.solarAssumptions.dataTimestamp).toBeTruthy();
          
          // Verify wind assumptions are present
          expect(estimate.windAssumptions).toBeDefined();
          expect(estimate.windAssumptions.capacityFactor).toBeGreaterThanOrEqual(0.2);
          expect(estimate.windAssumptions.capacityFactor).toBeLessThanOrEqual(0.4);
          expect(estimate.windAssumptions.uncertaintyFactor).toBeGreaterThanOrEqual(0.85);
          expect(estimate.windAssumptions.uncertaintyFactor).toBeLessThanOrEqual(0.95);
          expect(estimate.windAssumptions.airDensity).toBeCloseTo(1.225, 1);
          expect(estimate.windAssumptions.powerCoefficient).toBeGreaterThanOrEqual(0.35);
          expect(estimate.windAssumptions.powerCoefficient).toBeLessThanOrEqual(0.45);
          expect(estimate.windAssumptions.cutInSpeed).toBe(3.0);
          expect(estimate.windAssumptions.ratedSpeed).toBe(15.0);
          expect(estimate.windAssumptions.shutdownSpeed).toBe(25.0);
          expect(estimate.windAssumptions.dataSource).toBeTruthy();
          expect(estimate.windAssumptions.dataTimestamp).toBeTruthy();
          
          // Verify data quality indicators are present
          expect(estimate.dataQuality).toBeDefined();
          expect(['historical', 'real-time', 'mixed']).toContain(estimate.dataQuality.solarDataType);
          expect(['historical', 'real-time', 'mixed']).toContain(estimate.dataQuality.windDataType);
          expect(['high', 'medium', 'low']).toContain(estimate.dataQuality.solarConfidenceLevel);
          expect(['high', 'medium', 'low']).toContain(estimate.dataQuality.windConfidenceLevel);
          expect(estimate.dataQuality.lastUpdated).toBeTruthy();
        }
      ),
      { numRuns: 100 }
    );
  });
});
```

### Unit Testing

**Focus Areas:**
- Specific examples demonstrating correct behavior
- Edge cases (boundary values, empty inputs, maximum limits)
- Error conditions and exception handling
- Integration points between components

**Unit Test Examples:**

1. **Default Parameter Application:**
   - Test that missing solar parameters use 18% efficiency and 20 m² area
   - Test that missing wind parameters use 10m diameter, 35% efficiency, 10m height

2. **Recommendation Logic Examples:**
   - Test hybrid recommendation when irradiance = 5.0 and wind = 7.0
   - Test solar-only when irradiance = 5.0 and wind = 4.0
   - Test wind-only when irradiance = 3.0 and wind = 7.0
   - Test none when irradiance = 3.0 and wind = 4.0

3. **Error Handling Examples:**
   - Test geocoding failure displays error message
   - Test weather data unavailable shows notice
   - Test zero installation cost returns error
   - Test invalid coordinates return HTTP 400

4. **Edge Cases:**
   - Test comparison with exactly 5 locations (maximum)
   - Test comparison with 6 locations (should reject or limit)
   - Test 0% cloud cover (no reduction)
   - Test 100% cloud cover (80% reduction)
   - Test location at equator (latitude = 0)
   - Test location at poles (latitude = ±90)

5. **Frontend Page Structure:**
   - Test Home page renders map and search
   - Test Results page renders dashboard
   - Test Compare page renders comparison view
   - Test navigation between pages works

6. **Calculation Transparency Display:**
   - Test that Calculation Transparency Component displays all solar assumptions
   - Test that Calculation Transparency Component displays all wind assumptions
   - Test that tooltips explain each approximation factor
   - Test that data quality indicators are visible
   - Test that component updates when calculation parameters change

### Integration Testing

**API Integration Tests:**
- Test complete flow from frontend request to backend response
- Test external API integration with mock services
- Test database operations with test database
- Test error propagation through layers

**End-to-End Tests:**
- Test complete user workflows (search → analyze → save → compare)
- Test multi-location comparison workflow
- Test ROI calculation workflow
- Use Playwright or Cypress for browser automation

### Test Coverage Goals

- **Backend Go Code**: Minimum 80% line coverage
- **Frontend TypeScript Code**: Minimum 75% line coverage
- **Property Tests**: All 41 correctness properties must have corresponding tests
- **Critical Paths**: 100% coverage for energy calculations, ROI calculations, and recommendation logic

### Continuous Integration

- Run all tests on every pull request
- Run property tests with increased iterations (500+) on main branch
- Monitor test execution time and optimize slow tests
- Fail build on any test failure
- Generate and publish coverage reports

### Performance Testing

While not part of property-based testing, performance requirements should be validated:
- API response time < 3 seconds (load testing)
- Geocoding response < 2 seconds (integration testing)
- Dashboard update < 1 second (frontend performance testing)
- Use tools like k6 or Apache JMeter for load testing


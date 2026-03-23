# Backend Folder Structure

This document describes the MVC-like folder organization for the Stratos Power backend.

## Directory Layout

```
stratos-power-backend/
├── cmd/
│   └── server/
│       └── main.go                    # Application entry point
├── internal/
│   ├── controllers/                   # HTTP handlers/controllers
│   │   ├── energy_controller.go       # Energy estimation endpoints
│   │   ├── location_controller.go     # Location management endpoints
│   │   └── roi_controller.go          # ROI calculation endpoints
│   ├── routes/                        # Route definitions
│   │   └── routes.go                  # Route registration and middleware
│   ├── models/                        # Data models and structs
│   │   ├── energy.go                  # Energy-related data structures
│   │   ├── location.go                # Location data structures
│   │   ├── weather.go                 # Weather data structures
│   │   └── saved_location.go          # Saved location structures
│   ├── services/                      # Business logic layer
│   │   ├── solar_service.go           # Solar energy calculations
│   │   ├── wind_service.go            # Wind energy calculations
│   │   ├── weather_service.go         # Weather API integration
│   │   ├── forecast_service.go        # Forecast generation
│   │   ├── roi_service.go             # ROI calculations
│   │   ├── recommendation_service.go  # Recommendation engine
│   │   ├── location_service.go        # Location persistence logic
│   │   ├── geocoding_service.go       # Google Maps integration
│   │   ├── solar_data_service.go      # Solar irradiance data
│   │   └── wind_data_service.go       # Wind speed data
│   └── database/                      # Database operations
│       ├── db.go                      # Database connection and setup
│       ├── location_repository.go     # Location data access
│       └── cache_repository.go        # API cache data access (optional)
├── pkg/                               # Public packages (if needed)
├── go.mod
├── go.sum
└── .gitignore
```

## Layer Responsibilities

### cmd/server/
- **Purpose**: Application entry point
- **Files**: main.go
- **Responsibilities**:
  - Initialize database connection
  - Set up routes
  - Start HTTP server
  - Handle graceful shutdown

### internal/controllers/
- **Purpose**: HTTP request/response handling
- **Responsibilities**:
  - Parse HTTP requests (query params, body, URL params)
  - Validate input parameters
  - Call appropriate service methods
  - Format and return HTTP responses
  - Handle HTTP-specific errors (400, 404, 500)

### internal/routes/
- **Purpose**: Route configuration and middleware
- **Responsibilities**:
  - Register all API endpoints
  - Map routes to controller handlers
  - Apply middleware (CORS, logging, authentication)
  - Configure router (Gorilla Mux)

### internal/models/
- **Purpose**: Data structures and types
- **Responsibilities**:
  - Define structs for API requests/responses
  - Define domain models (Location, Energy, Weather)
  - Include JSON tags for serialization
  - Shared across all layers

### internal/services/
- **Purpose**: Business logic and external integrations
- **Responsibilities**:
  - Energy calculations (solar, wind)
  - External API integrations (weather, geocoding, solar/wind data)
  - Forecast generation
  - ROI calculations
  - Recommendation logic
  - Coordinate with database layer for persistence

### internal/database/
- **Purpose**: Data access layer
- **Responsibilities**:
  - Database connection management
  - CRUD operations (repositories)
  - Query execution
  - Transaction management
  - Cache management

## Data Flow

```
HTTP Request
    ↓
Routes (routes.go)
    ↓
Controller (energy_controller.go, location_controller.go, roi_controller.go)
    ↓
Service (solar_service.go, wind_service.go, location_service.go, etc.)
    ↓
Database Repository (location_repository.go, cache_repository.go)
    ↓
PostgreSQL/SQLite
```

## Benefits of This Structure

1. **Separation of Concerns**: Each layer has a clear, single responsibility
2. **Testability**: Services can be mocked for controller tests, repositories can be mocked for service tests
3. **Maintainability**: Easy to locate and modify specific functionality
4. **Scalability**: New features can be added without affecting existing code
5. **Standard Pattern**: Familiar to developers coming from other MVC frameworks
6. **Go Best Practices**: Follows standard Go project layout conventions

## Migration from Current Structure

Current structure:
```
cmd/server/main.go
internal/.gitkeep
pkg/.gitkeep
```

To migrate:
1. Create new folders: `internal/controllers/`, `internal/routes/`, `internal/models/`, `internal/services/`, `internal/database/`
2. Move business logic from main.go to appropriate service files
3. Create controller files to handle HTTP logic
4. Create routes.go to register all endpoints
5. Define models in separate files by domain
6. Implement database layer with repositories
7. Update main.go to use the new structure

## Example: Energy Estimation Flow

1. **Request**: `GET /api/energy?lat=37.7749&lng=-122.4194&solar_area=20&solar_efficiency=18`

2. **routes.go**: Routes request to `EnergyController.HandleGetEnergy`

3. **energy_controller.go**:
   - Parses query parameters
   - Validates coordinates
   - Calls `SolarService.CalculateSolarEnergy()`
   - Calls `WindService.CalculateWindEnergy()`
   - Calls `ForecastService.GenerateForecast()`
   - Calls `RecommendationService.GenerateRecommendation()`
   - Assembles response
   - Returns JSON

4. **solar_service.go**:
   - Calls `SolarDataService.GetSolarIrradiance()` for historical data
   - Calls `WeatherService.GetCloudCover()` for real-time adjustment
   - Performs calculations
   - Returns SolarEnergyResponse

5. **solar_data_service.go**:
   - Checks cache in `CacheRepository`
   - If not cached, calls external API (NREL, NASA POWER)
   - Stores result in cache
   - Returns solar irradiance value

6. **Response**: JSON with complete energy estimate data

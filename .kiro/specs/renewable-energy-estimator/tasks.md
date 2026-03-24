# Implementation Plan: Stratos Power - Renewable Energy Estimator

## Overview

This implementation plan breaks down the Stratos Power renewable energy estimator into sequential, incremental tasks. The platform consists of a Go backend API for energy calculations and a Next.js frontend for user interaction and visualization. The implementation follows a bottom-up approach: infrastructure setup, backend services, frontend components, integrations, and testing.

## Tasks

- [ ] 1. Project setup and infrastructure
  - [x] 1.1 Initialize Go backend project structure
    - Create Go module with `go mod init`
    - Set up directory structure with MVC-like organization:
      - `cmd/server/` - Application entry point
      - `internal/controllers/` - HTTP handlers/controllers
      - `internal/routes/` - Route definitions
      - `internal/models/` - Data models and structs
      - `internal/services/` - Business logic layer
      - `internal/database/` - Database operations
      - `pkg/` - Public packages (if needed)
    - Create main.go entry point with basic HTTP server in `cmd/server/`
    - Add `.gitignore` for Go and Node.js
    - _Requirements: 15.1_
  
  - [x] 1.2 Initialize Next.js frontend project
    - Create Next.js 14+ project with TypeScript and App Router
    - Configure Tailwind CSS for styling
    - Set up project structure: `app/`, `components/`, `lib/`, `types/`
    - _Requirements: 16.1, 16.2, 16.3_
  
  - [x] 1.3 Set up database schema and migrations
    - Create PostgreSQL database schema for `saved_locations` table
    - Create optional `api_cache` table for external API caching
    - Add database migration scripts or use migration tool
    - Configure database connection in Go backend
    - _Requirements: 17.1, 17.2_
  
  - [x] 1.4 Configure environment variables and secrets
    - Create `.env.example` files for both backend and frontend
    - Configure Google Maps API key
    - Configure Weather API credentials
    - Configure Solar/Wind data API credentials
    - Configure database connection string
    - _Requirements: 1.3, 8.1, 9.1_

- [ ] 2. Backend core data models and utilities
  - [x] 2.1 Implement Go data models in internal/models/
    - Create `internal/models/location.go` with Coordinates, Location structs
    - Create `internal/models/energy.go` with SolarConfig, WindConfig, SolarEstimate, WindEstimate, EnergyEstimate, SolarOptimization, WindOptimization, MonthlyForecast, Recommendation, ROIAnalysis, SolarCalculationAssumptions, WindCalculationAssumptions, DataQualityIndicators structs
    - Create `internal/models/weather.go` with WeatherData struct
    - Create `internal/models/saved_location.go` with SavedLocation struct
    - Add JSON tags for API serialization
    - _Requirements: 15.2, 15.3, 15.4, 15.5_

  - [x] 2.2 Implement input validation utilities in internal/services/
    - Create validation helper functions in a shared validation package or utility file
    - Create coordinate validation (latitude: -90 to 90, longitude: -180 to 180)
    - Create solar parameter validation (area > 0, efficiency 0-100)
    - Create wind parameter validation (diameter > 0, efficiency 0-100, height > 0)
    - Create ROI parameter validation (cost > 0, rate > 0)
    - Return descriptive error messages for invalid inputs
    - _Requirements: 15.7, 11.5_
  
  - [ ]* 2.3 Write property tests for input validation
    - **Property 1: Location geocoding produces valid coordinates**
    - **Validates: Requirements 1.2**

- [ ] 3. Backend external API integration services
  - [x] 3.1 Implement Google Maps Geocoding service in internal/services/geocoding_service.go
    - Create HTTP client for Google Maps Geocoding API
    - Implement forward geocoding (address to coordinates)
    - Implement reverse geocoding (coordinates to address)
    - Add caching layer (24 hours for geocoding results)
    - Handle API failures with descriptive errors
    - _Requirements: 1.1, 1.2, 1.3, 2.2, 2.3_
  
  - [x] 3.2 Implement Weather API integration service in internal/services/weather_service.go
    - Create HTTP client for Weather API (OpenWeatherMap or similar)
    - Implement GetCurrentWeather method
    - Implement GetCloudCover method
    - Implement GetRealTimeWindSpeed method
    - Add caching layer (15 minutes for weather data)
    - Handle API failures gracefully with fallback to historical data
    - _Requirements: 8.1, 8.4, 9.1, 9.4_
  
  - [x] 3.3 Implement Solar Irradiance data service in internal/services/solar_data_service.go
    - Create HTTP client for solar data API (NREL NSRDB, NASA POWER, or similar)
    - Implement method to fetch Peak Sun Hours (PSH) for coordinates
    - Add caching layer (30 days for historical solar data)
    - Handle API failures with retry logic
    - _Requirements: 3.1, 3.7_
  
  - [x] 3.4 Implement Wind Speed data service in internal/services/wind_data_service.go
    - Create HTTP client for wind data API (NREL Wind Toolkit, NASA POWER, or similar)
    - Implement method to fetch average wind speed for coordinates
    - Implement method to fetch Weibull distribution parameters if available
    - Add caching layer (30 days for historical wind data)
    - Handle API failures with retry logic
    - _Requirements: 4.1, 4.7_
  
  - [ ]* 3.5 Write property tests for external API services
    - **Property 4: Solar irradiance is retrieved for all locations**
    - **Validates: Requirements 3.1**
    - **Property 7: Wind speed is retrieved for all locations**
    - **Validates: Requirements 4.1**

- [ ] 4. Backend energy calculation services
  - [ ] 4.1 Implement Solar Energy Calculation Service in internal/services/solar_service.go
    - Implement CalculateSolarEnergy method using PSH methodology
    - Apply formula: E_daily = PSH × A × η × L (system loss factor)
    - Apply weather adjustment for cloud cover: E_adj = E_daily × (1 - 0.75 × C/100)
    - Apply uncertainty factor (0.85-0.95) for conservative estimates
    - Calculate monthly output: E_monthly = E_adj × days_in_month
    - Return SolarEnergyResponse with all calculated values
    - _Requirements: 3.1, 3.2, 3.3, 3.5, 3.6_

  - [ ]* 4.2 Write property tests for solar energy calculations
    - **Property 5: Solar calculations use provided parameters**
    - **Validates: Requirements 3.2, 3.3**
    - **Property 6: Solar energy output follows calculation formula**
    - **Validates: Requirements 3.5, 3.6**
    - **Property 17: Cloud cover reduces solar output**
    - **Validates: Requirements 8.2, 8.3**
    - **Property 35: System loss factor is applied to solar calculations**
    - **Validates: Requirements 3.5, 3.6**
    - **Property 39: Solar tilt uses 0.9 latitude factor**
    - **Validates: Requirements 5.1**
  
  - [ ] 4.3 Implement Wind Energy Calculation Service in internal/services/wind_service.go
    - Implement CalculateWindEnergy method using turbine model
    - Adjust wind speed for hub height: V = V_ref × (H / H_ref)^0.14
    - Calculate power: P = 0.5 × ρ × A × V³ × C_p
    - Apply capacity factor (0.2-0.4): E_daily = (P_rated × 24 × CF) / 1000
    - Implement turbine operating limits (cut-in: 3 m/s, rated: 15 m/s, shutdown: 25 m/s)
    - Apply uncertainty factor (0.85-0.95) for conservative estimates
    - Calculate monthly output: E_monthly = E_daily × days_in_month
    - Return WindEnergyResponse with all calculated values
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.6_
  
  - [ ]* 4.4 Write property tests for wind energy calculations
    - **Property 8: Wind calculations use provided parameters**
    - **Validates: Requirements 4.2, 4.3, 4.4**
    - **Property 9: Wind speed adjusts with hub height**
    - **Validates: Requirements 4.4**
    - **Property 10: Wind energy output follows turbine model**
    - **Validates: Requirements 4.6**
    - **Property 37: Wind turbine respects operating limits**
    - **Validates: Requirements 4.6**
    - **Property 38: Capacity factor affects wind output**
    - **Validates: Requirements 4.6**
  
  - [ ] 4.5 Implement Solar Optimization Service in internal/services/solar_service.go
    - Calculate optimal tilt angle: θ_optimal = 0.9 × latitude
    - Determine optimal orientation based on hemisphere (North/South)
    - Calculate improvement percentage for optimal vs current configuration
    - Return SolarOptimization with recommendations
    - _Requirements: 5.1, 5.2, 5.3, 5.4, 5.5, 5.6_
  
  - [ ]* 4.6 Write property tests for solar optimization
    - **Property 11: Solar tilt angle is based on latitude**
    - **Validates: Requirements 5.1, 5.3**
    - **Property 12: Solar orientation is based on hemisphere**
    - **Validates: Requirements 5.2, 5.4**
    - **Property 13: Solar optimization improvement is calculated**
    - **Validates: Requirements 5.5**
  
  - [ ] 4.7 Implement Wind Optimization Service in internal/services/wind_service.go
    - Suggest optimal hub height based on wind speed gradient
    - Recommend optimal rotor diameter based on average wind speed
    - Calculate improvement percentage for optimal vs default configuration
    - Return WindOptimization with recommendations
    - _Requirements: 6.1, 6.2, 6.3, 6.4, 6.5, 6.6_
  
  - [ ]* 4.8 Write property tests for wind optimization
    - **Property 14: Wind optimization suggests hub height and turbine size**
    - **Validates: Requirements 6.1, 6.2, 6.3, 6.4**
    - **Property 15: Wind optimization improvement is calculated**
    - **Validates: Requirements 6.5**

- [ ] 5. Backend forecast and recommendation services
  - [ ] 5.1 Implement Forecast Engine Service in internal/services/forecast_service.go
    - Generate 12-month solar energy forecast with seasonal variations
    - Generate 12-month wind energy forecast with seasonal variations
    - Return MonthlyForecast array with month names and output values
    - Provide data in both tabular and chart-ready formats
    - _Requirements: 10.1, 10.2, 10.3, 10.4_

  - [ ]* 5.2 Write property tests for forecast engine
    - **Property 19: Forecast generates 12 months of data**
    - **Validates: Requirements 10.1, 10.2, 10.3**
    - **Property 20: Forecast provides multiple output formats**
    - **Validates: Requirements 10.4**
  
  - [ ] 5.3 Implement ROI Calculator Service in internal/services/roi_service.go
    - Calculate payback period: installation_cost / annual_savings
    - Calculate monthly savings: monthly_output × electricity_rate
    - Calculate annual savings: monthly_savings × 12
    - Format all financial metrics with two decimal precision
    - Validate positive installation cost and electricity rate
    - _Requirements: 11.1, 11.2, 11.3, 11.4, 11.5_
  
  - [ ]* 5.4 Write property tests for ROI calculator
    - **Property 21: ROI payback period calculation**
    - **Validates: Requirements 11.1**
    - **Property 22: ROI savings calculations**
    - **Validates: Requirements 11.2, 11.3**
    - **Property 23: Financial metrics have two decimal precision**
    - **Validates: Requirements 11.4**
  
  - [ ] 5.5 Implement Recommendation Engine Service in internal/services/recommendation_service.go
    - Evaluate solar viability: irradiance > 4.5 kWh/m²/day
    - Evaluate wind viability: avg_wind_speed > 6 m/s
    - Generate recommendation: hybrid, solar-only, wind-only, or none
    - Provide reasoning based on calculated metrics
    - _Requirements: 12.1, 12.2, 12.3, 12.4, 12.5, 12.6, 12.7, 12.8, 12.9_
  
  - [ ]* 5.6 Write property tests for recommendation engine
    - **Property 24: Solar viability classification by threshold**
    - **Validates: Requirements 12.1, 12.3**
    - **Property 25: Wind viability classification by threshold**
    - **Validates: Requirements 12.2, 12.4**

- [ ] 6. Backend location persistence service and database layer
  - [ ] 6.1 Implement database connection and setup in internal/database/db.go
    - Initialize PostgreSQL or SQLite database connection
    - Configure connection pooling
    - Provide database instance to repositories
    - _Requirements: 1.3_
  
  - [ ] 6.2 Implement Location Repository in internal/database/location_repository.go
    - Implement Create method to save locations with UUID generation
    - Implement FindAll method to retrieve all saved locations
    - Implement FindByID method for single location retrieval
    - Implement Delete method
    - Handle JSONB storage for complete EnergyEstimate
    - Handle database errors gracefully
    - _Requirements: 13.1, 13.2, 13.3, 13.4, 13.5, 17.1, 17.2_
  
  - [ ] 6.3 Implement Location Service in internal/services/location_service.go
    - Implement SaveLocation method that uses location repository
    - Implement GetLocations method to retrieve all saved locations
    - Implement GetLocationByID method for single location retrieval
    - Implement DeleteLocation method
    - Coordinate between service layer and database layer
    - _Requirements: 13.1, 13.2, 13.3, 13.4, 13.5, 17.1, 17.2_
  
  - [ ]* 6.4 Write property tests for location persistence
    - **Property 26: Location persistence round-trip**
    - **Validates: Requirements 13.2, 17.1, 17.2**
    - **Property 27: Unique identifiers for saved locations**
    - **Validates: Requirements 13.3**
    - **Property 28: Saved locations are retrievable**
    - **Validates: Requirements 13.4**
    - **Property 29: Location deletion removes from storage**
    - **Validates: Requirements 13.5**

- [ ] 7. Backend API endpoints, controllers, and routing
  - [ ] 7.1 Implement Energy Controller in internal/controllers/energy_controller.go
    - Create HandleGetEnergy method for GET /api/energy endpoint
    - Parse query parameters: lat, lng, solar_area, solar_efficiency, wind_diameter, wind_efficiency, wind_height
    - Validate coordinate parameters
    - Call Solar and Wind calculation services
    - Call Forecast Engine service
    - Call Recommendation Engine service
    - Assemble complete EnergyEstimate response with assumptions and data quality indicators
    - Return JSON response with all energy data
    - Handle errors with HTTP 400 for invalid inputs
    - _Requirements: 15.1, 15.2, 15.3, 15.4, 15.5, 15.6, 15.7, 15.8_
  
  - [ ]* 7.2 Write property tests for energy endpoint
    - **Property 32: API returns complete energy data**
    - **Validates: Requirements 15.2, 15.3, 15.4, 15.5, 15.6**
    - **Property 33: API validates coordinate parameters**
    - **Validates: Requirements 15.7**
    - **Property 40: Data source and quality indicators are provided**
    - **Validates: Requirements 8.4, 9.4**
    - **Property 41: Calculation assumptions are displayed with results**
    - **Validates: Requirements 7.1, 7.2**

  - [ ] 7.3 Implement Location Controller in internal/controllers/location_controller.go
    - Create HandleSaveLocation method for POST /api/locations endpoint
    - Create HandleGetLocations method for GET /api/locations endpoint
    - Create HandleDeleteLocation method for DELETE /api/locations/:id endpoint
    - Parse request body with location name, coordinates, and energy data
    - Parse location ID from URL path for delete
    - Call Location Service methods
    - Return appropriate HTTP status codes (201 Created, 200 OK)
    - Handle errors with descriptive messages
    - _Requirements: 13.1, 13.2, 13.4, 13.5_
  
  - [ ] 7.4 Implement ROI Controller in internal/controllers/roi_controller.go
    - Create HandleCalculateROI method for POST /api/roi endpoint
    - Parse request body with monthly_energy_output, installation_cost, electricity_rate
    - Call ROI Calculator Service
    - Return JSON response with payback period and savings
    - Handle errors for invalid inputs
    - _Requirements: 11.1, 11.2, 11.3, 11.4_
  
  - [ ] 7.5 Implement routing in internal/routes/routes.go
    - Create SetupRoutes function to register all endpoints
    - Register GET /api/energy with Energy Controller
    - Register POST /api/locations with Location Controller
    - Register GET /api/locations with Location Controller
    - Register DELETE /api/locations/:id with Location Controller
    - Register POST /api/roi with ROI Controller
    - Add CORS middleware for frontend communication
    - Configure Gorilla Mux router
    - _Requirements: 15.1_
  
  - [ ] 7.6 Update cmd/server/main.go to use new routing
    - Import routes package
    - Call SetupRoutes to configure router
    - Remove old health check endpoint (move to routes if needed)
    - _Requirements: 15.1_
  
  - [ ]* 7.7 Write integration tests for API endpoints
    - Test complete flow from request to response for each endpoint
    - Test error handling and validation
    - Use mock external API services

- [ ] 8. Checkpoint - Backend API complete
  - Ensure all backend tests pass, ask the user if questions arise.

- [ ] 9. Frontend TypeScript types and utilities
  - [ ] 9.1 Define TypeScript interfaces and types
    - Create types for Coordinates, Location, SolarConfig, WindConfig
    - Create types for SolarEstimate, WindEstimate, EnergyEstimate
    - Create types for MonthlyForecast, Recommendation, ROIAnalysis
    - Create types for SavedLocation, WeatherData
    - Create types for SolarCalculationAssumptions, WindCalculationAssumptions, DataQualityIndicators
    - _Requirements: 3.2, 3.3, 4.2, 4.3, 4.4_
  
  - [ ] 9.2 Implement API client utilities
    - Create fetch wrapper for backend API calls
    - Implement getEnergyEstimate function
    - Implement saveLocation, getLocations, deleteLocation functions
    - Implement calculateROI function
    - Add error handling and type safety
    - _Requirements: 15.1, 15.8_
  
  - [ ] 9.3 Set up React Query for API state management
    - Configure React Query client
    - Create custom hooks for energy data fetching
    - Create custom hooks for location management
    - Add loading and error states
    - _Requirements: 16.5_

- [ ] 10. Frontend location selection components
  - [ ] 10.1 Implement Location Selector Component with search
    - Create search input for location queries
    - Integrate Google Maps Geocoding API for location suggestions
    - Display location suggestions list
    - Handle location selection and emit coordinates
    - Display selected location name and coordinates
    - Handle geocoding errors with descriptive messages
    - _Requirements: 1.1, 1.2, 1.3, 1.4_
  
  - [ ]* 10.2 Write property tests for location selector
    - **Property 2: Map click coordinates are captured**
    - **Validates: Requirements 2.1**
    - **Property 3: Reverse geocoding attempts location name retrieval**
    - **Validates: Requirements 2.2, 2.3**

  - [ ] 10.3 Implement interactive map component
    - Integrate Google Maps JavaScript API or Leaflet
    - Handle map click events to capture coordinates
    - Perform reverse geocoding on click
    - Display marker at selected location
    - Update map center and zoom based on search results
    - _Requirements: 2.1, 2.2, 2.3, 2.4_
  
  - [ ] 10.4 Integrate Location Selector with map on Home page
    - Create Home page layout with search and map
    - Wire location selection to trigger energy estimate fetch
    - Display loading indicators during geocoding
    - _Requirements: 16.1, 16.5_

- [ ] 11. Frontend energy configuration components
  - [ ] 11.1 Implement Energy Configuration Component
    - Create input forms for solar panel parameters (area, efficiency, system loss factor)
    - Create input forms for wind turbine parameters (diameter, efficiency, hub height, rated power, capacity factor)
    - Provide default values for all parameters
    - Validate user inputs (positive values, ranges)
    - Display parameter units and descriptions
    - Emit configuration changes to parent component
    - _Requirements: 3.2, 3.3, 3.4, 4.2, 4.3, 4.4, 4.5_
  
  - [ ] 11.2 Add Energy Configuration to Home page
    - Display configuration form below location selector
    - Update energy estimates when configuration changes
    - _Requirements: 3.2, 3.3, 4.2, 4.3, 4.4_

- [ ] 12. Frontend visualization and dashboard components
  - [ ] 12.1 Implement Visualization Dashboard Component
    - Display solar vs wind energy comparison chart using Chart.js or Recharts
    - Render monthly trend charts for solar energy
    - Render monthly trend charts for wind energy
    - Show current energy output estimates (daily and monthly)
    - Display optimization suggestions for both solar and wind
    - Render ROI metrics if available
    - Provide interactive chart tooltips with detailed values
    - Update visualizations within 1 second when new data received
    - _Requirements: 7.1, 7.2, 7.3, 7.4_
  
  - [ ]* 12.2 Write property tests for visualization dashboard
    - **Property 16: Visualization dashboard displays both energy types**
    - **Validates: Requirements 7.1, 7.2**
  
  - [ ] 12.3 Implement Calculation Transparency Component
    - Display all solar calculation assumptions (system loss factor, uncertainty factor, panel efficiency, panel area, data source, timestamp)
    - Display all wind calculation assumptions (capacity factor, uncertainty factor, air density, power coefficient, turbine operating limits, hub height, rotor diameter, data source, timestamp)
    - Display data quality indicators (data type, confidence level, weather data availability, last updated)
    - Provide tooltips or expandable sections explaining each factor
    - Update dynamically when calculation parameters change
    - _Requirements: 7.1, 7.2, 8.4, 9.4_
  
  - [ ]* 12.4 Write property tests for calculation transparency
    - **Property 41: Calculation assumptions are displayed with results**
    - **Validates: Requirements 7.1, 7.2**
  
  - [ ] 12.5 Create Results page with dashboard and transparency
    - Create Results page layout
    - Display Visualization Dashboard Component
    - Display Calculation Transparency Component below dashboard
    - Add navigation back to Home page
    - _Requirements: 16.2_

- [ ] 13. Frontend ROI and recommendation components
  - [ ] 13.1 Implement ROI Input Component
    - Create input form for installation cost
    - Create input form for electricity rate
    - Validate positive values
    - Call ROI calculation API
    - Display calculated payback period, monthly savings, annual savings
    - Format financial metrics with two decimal precision
    - Handle errors for invalid inputs
    - _Requirements: 11.1, 11.2, 11.3, 11.4, 11.5_
  
  - [ ] 13.2 Implement Recommendation Display Component
    - Display recommendation type (solar, wind, hybrid, none)
    - Display reasoning based on calculated metrics
    - Use visual indicators (icons, colors) for recommendation types
    - _Requirements: 12.5, 12.6, 12.7, 12.8, 12.9_
  
  - [ ] 13.3 Add ROI and Recommendation to Results page
    - Display ROI Input Component on Results page
    - Display Recommendation Component on Results page
    - _Requirements: 11.1, 12.9_

- [ ] 14. Frontend location management components
  - [ ] 14.1 Implement Saved Locations Component
    - Display list of all saved locations
    - Show summary metrics for each location (solar output, wind output, recommendation)
    - Provide save button to save current location
    - Provide delete button for each saved location
    - Enable selection for comparison (checkboxes or multi-select)
    - Handle save/delete operations with loading states
    - Display errors for failed operations
    - _Requirements: 13.1, 13.2, 13.3, 13.4, 13.5_
  
  - [ ] 14.2 Add Saved Locations to Results page
    - Display Saved Locations Component on Results page
    - Wire save button to current location and energy data
    - Update list after save/delete operations
    - _Requirements: 13.1, 13.4, 13.5_

- [ ] 15. Frontend location comparison feature
  - [ ] 15.1 Implement Location Comparison Component
    - Display side-by-side comparison view for selected locations (up to 5)
    - Show solar energy output for each location
    - Show wind energy output for each location
    - Show ROI metrics for each location
    - Render monthly trend charts for each location
    - Render solar vs wind comparison charts for each location
    - Highlight location with best overall renewable energy potential
    - Allow location deselection
    - _Requirements: 14.1, 14.2, 14.3, 14.4, 14.5, 14.6, 14.7, 14.8, 14.9_
  
  - [ ]* 15.2 Write property tests for location comparison
    - **Property 30: Comparison view displays complete data**
    - **Validates: Requirements 14.1, 14.2, 14.3, 14.4, 14.5, 14.6**
    - **Property 31: Best location is highlighted in comparison**
    - **Validates: Requirements 14.8**
  
  - [ ] 15.3 Create Compare page
    - Create Compare page layout
    - Display Location Comparison Component
    - Add navigation to Home and Results pages
    - Handle case when fewer than 2 locations selected
    - _Requirements: 16.3, 14.9_

- [ ] 16. Frontend navigation and page structure
  - [ ] 16.1 Implement navigation component
    - Create navigation bar with links to Home, Results, Compare pages
    - Highlight active page
    - Make navigation responsive for mobile devices
    - _Requirements: 16.4_
  
  - [ ] 16.2 Add navigation to all pages
    - Add navigation component to Home page
    - Add navigation component to Results page
    - Add navigation component to Compare page
    - _Requirements: 16.4_
  
  - [ ]* 16.3 Write property tests for loading indicators
    - **Property 34: Loading indicators during data fetch**
    - **Validates: Requirements 16.5**

- [ ] 17. Frontend weather adjustment display
  - [ ] 17.1 Implement Weather Adjustment Display Component
    - Display current cloud cover percentage
    - Display current wind speed
    - Show weather-adjusted solar output vs base output
    - Show weather-adjusted wind output vs base output
    - Display notice when weather data is unavailable
    - _Requirements: 8.1, 8.2, 8.3, 8.4, 9.1, 9.2, 9.3, 9.4_
  
  - [ ]* 17.2 Write property tests for weather adjustments
    - **Property 17: Cloud cover reduces solar output**
    - **Validates: Requirements 8.2, 8.3**
    - **Property 18: Real-time wind speed is used when available**
    - **Validates: Requirements 9.2, 9.3**
  
  - [ ] 17.3 Add Weather Adjustment Display to Results page
    - Display Weather Adjustment Component on Results page
    - Update when new weather data is fetched
    - _Requirements: 8.1, 9.1_

- [ ] 18. Checkpoint - Frontend core features complete
  - Ensure all frontend tests pass, ask the user if questions arise.

- [ ] 19. Integration and end-to-end testing
  - [ ]* 19.1 Write integration tests for complete user workflows
    - Test search → analyze → save → compare workflow
    - Test multi-location comparison workflow
    - Test ROI calculation workflow
    - Use Playwright or Cypress for browser automation
  
  - [ ]* 19.2 Write end-to-end tests for error scenarios
    - Test geocoding failure handling
    - Test weather data unavailable handling
    - Test external API failures
    - Test database operation failures

- [ ] 20. Performance optimization and caching
  - [ ] 20.1 Implement API response caching in backend
    - Add caching for geocoding results (24 hours)
    - Add caching for weather data (15 minutes)
    - Add caching for solar/wind data (30 days)
    - Use api_cache table or in-memory cache
    - _Requirements: 15.8_
  
  - [ ] 20.2 Optimize frontend data fetching
    - Implement React Query caching strategies
    - Add stale-while-revalidate for saved locations
    - Debounce search input to reduce API calls
    - _Requirements: 16.5_
  
  - [ ]* 20.3 Conduct performance testing
    - Test API response time < 3 seconds for energy endpoint
    - Test geocoding response < 2 seconds
    - Test dashboard update < 1 second
    - Use k6 or Apache JMeter for load testing

- [ ] 21. Error handling and user feedback
  - [ ] 21.1 Implement comprehensive error handling in backend
    - Add timeout handling (5 seconds for external APIs, 10 seconds for calculations)
    - Implement retry logic with exponential backoff for external APIs
    - Implement circuit breaker pattern for repeated failures
    - Return consistent error response format with error code and details
    - _Requirements: 1.4, 2.4, 8.4, 9.4_
  
  - [ ] 21.2 Implement error display in frontend
    - Create error notification component
    - Display descriptive error messages for all error scenarios
    - Provide retry options for failed operations
    - Show fallback UI when data is unavailable
    - _Requirements: 1.4, 2.4, 8.4, 9.4_

- [ ] 22. Deployment preparation
  - [ ] 22.1 Create Docker configuration for backend
    - Create Dockerfile for Go backend
    - Create docker-compose.yml with backend and database services
    - Configure environment variables for production
    - _Requirements: 15.1_
  
  - [ ] 22.2 Configure Next.js for production deployment
    - Set up environment variables for production
    - Configure API base URL for backend communication
    - Optimize build configuration
    - _Requirements: 16.1_
  
  - [ ] 22.3 Create deployment documentation
    - Document environment variable requirements
    - Document database setup and migration steps
    - Document API key configuration for external services
    - Provide deployment instructions for backend and frontend

- [ ] 23. Final checkpoint - Complete system integration
  - Ensure all tests pass, ask the user if questions arise.

## Notes

- Tasks marked with `*` are optional and can be skipped for faster MVP
- Each task references specific requirements for traceability
- Checkpoints ensure incremental validation at major milestones
- Property tests validate universal correctness properties from the design document
- Unit tests and integration tests validate specific examples and edge cases
- The implementation follows a bottom-up approach: infrastructure → backend → frontend → integration
- External API integrations should handle failures gracefully with fallbacks
- All financial metrics must be formatted with two decimal precision
- Weather adjustments should display notices when real-time data is unavailable
- Calculation transparency is a key feature - all assumptions must be visible to users

### Backend Folder Structure

The backend follows an MVC-like pattern with clear separation of concerns:

- **cmd/server/** - Application entry point (main.go)
- **internal/controllers/** - HTTP handlers that process requests and return responses
- **internal/routes/** - Route definitions and middleware configuration
- **internal/models/** - Data structures and types shared across the application
- **internal/services/** - Business logic layer (energy calculations, external API integrations)
- **internal/database/** - Database connection and data access layer (repositories)
- **pkg/** - Public packages that could be imported by other projects (if needed)

This structure provides:
- Clear separation between HTTP handling (controllers), business logic (services), and data access (database)
- Easy testing with mockable service interfaces
- Maintainable codebase with well-defined responsibilities
- Standard Go project layout that's familiar to Go developers

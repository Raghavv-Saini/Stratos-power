# Wind Data Service

## Overview

The Wind Data Service provides historical wind speed data and Weibull distribution parameters for any geographic location. It integrates with external wind data APIs (NASA POWER by default) and implements caching to minimize API calls and improve performance.

## Features

- **Wind Speed Retrieval**: Fetches average annual wind speed at 10m reference height
- **Weibull Parameters**: Estimates Weibull distribution parameters (k, c) for wind speed modeling
- **Caching**: In-memory cache with 30-day TTL for historical wind data
- **Retry Logic**: Exponential backoff retry mechanism for API failures
- **Validation**: Comprehensive input validation and error handling

## API Integration

### Default Provider: NASA POWER

The service uses NASA POWER (Prediction Of Worldwide Energy Resources) API by default:
- **Endpoint**: `https://power.larc.nasa.gov/api/temporal/monthly/point`
- **Parameters**: WS10M (Wind Speed at 10 Meters), WS50M (Wind Speed at 50 Meters)
- **Coverage**: Global
- **Resolution**: Monthly averages
- **No API Key Required**: Free for basic usage

### Alternative Providers

The service can be configured to use other wind data providers:
- **NREL Wind Toolkit**: High-resolution US wind data (requires API key)
- **Global Wind Atlas**: Worldwide wind resource data
- **Local meteorological services**: Regional wind data

## Configuration

### Environment Variables

```bash
# Wind data API configuration
WIND_DATA_API_URL=https://power.larc.nasa.gov/api/temporal/monthly/point
WIND_DATA_API_KEY=your_api_key_here  # Optional, for NREL or other providers

# Cache configuration
CACHE_WIND_DATA_TTL=2592000  # 30 days in seconds (default)
```

## Usage

### Basic Usage

```go
import (
    "context"
    "stratos-power-backend/internal/models"
    "stratos-power-backend/internal/services"
)

// Create service instance
windService := services.NewWindDataService()

// Get wind speed for a location
coords := models.Coordinates{
    Latitude:  37.7749,
    Longitude: -122.4194,
}

windSpeed, err := windService.GetWindSpeed(context.Background(), coords)
if err != nil {
    // Handle error
}

// windSpeed is in m/s at 10m reference height
fmt.Printf("Average wind speed: %.2f m/s\n", windSpeed)
```

### Getting Weibull Parameters

```go
// Get Weibull distribution parameters
params, err := windService.GetWeibullParameters(context.Background(), coords)
if err != nil {
    // Handle error
}

if params != nil {
    fmt.Printf("Weibull k (shape): %.2f\n", params.K)
    fmt.Printf("Weibull c (scale): %.2f\n", params.C)
} else {
    fmt.Println("Weibull parameters not available")
}
```

## Data Model

### Wind Speed

- **Unit**: meters per second (m/s)
- **Reference Height**: 10 meters
- **Type**: Annual average from monthly data
- **Range**: 0-50 m/s (typical average wind speeds)

### Weibull Parameters

The Weibull distribution models wind speed variability:

```
f(v) = (k/c) × (v/c)^(k-1) × exp(-(v/c)^k)
```

Where:
- **k (shape parameter)**: Typically 1.5-3.0
  - Lower k = more variable wind
  - Higher k = more consistent wind
- **c (scale parameter)**: Related to mean wind speed
  - Approximately 1.1-1.3 times the mean wind speed

### Capacity Factor Estimation

Weibull parameters can be used to estimate turbine capacity factor:

```go
// Simplified capacity factor estimation
func estimateCapacityFactor(avgWindSpeed float64) float64 {
    if avgWindSpeed < 5.0 {
        return 0.20 // Low wind areas
    } else if avgWindSpeed < 7.0 {
        return 0.30 // Medium wind areas
    } else {
        return 0.40 // High wind areas
    }
}
```

## Caching Strategy

### Cache Key

Cache keys are generated from coordinates rounded to 2 decimal places (~1km precision):

```go
cacheKey := fmt.Sprintf("%.2f,%.2f", latitude, longitude)
```

### Cache TTL

- **Default**: 30 days
- **Rationale**: Historical wind data changes slowly (annual updates)
- **Configurable**: Via `CACHE_WIND_DATA_TTL` environment variable

### Cache Cleanup

- Automatic cleanup when cache exceeds 1000 entries
- Expired entries removed during cleanup
- Thread-safe with read-write mutex

## Error Handling

### Validation Errors

```go
// Invalid latitude
err := "invalid latitude: must be between -90 and 90"

// Invalid longitude
err := "invalid longitude: must be between -180 and 180"

// Invalid wind speed value
err := "invalid wind speed value: 100.00 m/s"
```

### API Errors

```go
// API request failed
err := "wind data API request failed: connection timeout"

// API returned error status
err := "wind data API returned status 500"

// No data available
err := "no wind speed data available for location"
```

### Retry Logic

- **Max Retries**: 3 attempts
- **Backoff**: Exponential (1s, 2s, 4s)
- **No Retry**: Validation errors are not retried

## Testing

### Unit Tests

```bash
# Run all wind data service tests
go test -v ./internal/services -run TestWindDataService

# Run specific test
go test -v ./internal/services -run TestGetWindSpeed_ValidCoordinates
```

### Integration Tests

Integration tests make real API calls and are skipped by default:

```bash
# Run integration tests
INTEGRATION_TEST=true go test -v ./internal/services -run TestWindDataService_Integration
```

Integration tests verify:
- Real API connectivity
- Data quality for various locations
- Caching performance
- Retry logic with timeouts

## Performance

### Typical Response Times

- **First Request** (API call): 1-3 seconds
- **Cached Request**: < 1 millisecond
- **Retry with Backoff**: Up to 7 seconds (3 attempts)

### API Rate Limits

NASA POWER API:
- No strict rate limits for basic usage
- Recommended: < 100 requests per minute
- Cache helps minimize API calls

## Data Quality

### NASA POWER Data Characteristics

- **Temporal Coverage**: 1981-present
- **Spatial Resolution**: 0.5° x 0.625° (~50km)
- **Update Frequency**: Annual
- **Validation**: Satellite-derived, validated against ground stations

### Weibull Parameter Estimation

The service estimates Weibull parameters from monthly averages:
- **Method**: Method of moments approximation
- **Accuracy**: Moderate (better with hourly data)
- **Validation**: k clamped to [1.5, 3.0], c validated positive

## Best Practices

1. **Use Caching**: Let the service cache results for repeated queries
2. **Handle Nil Weibull**: Not all locations have Weibull parameters
3. **Validate Results**: Check wind speed is in reasonable range
4. **Context Timeouts**: Use context with timeout for API calls
5. **Error Handling**: Distinguish between validation and API errors

## Example: Complete Wind Analysis

```go
func analyzeWindPotential(coords models.Coordinates) error {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    windService := services.NewWindDataService()

    // Get wind speed
    windSpeed, err := windService.GetWindSpeed(ctx, coords)
    if err != nil {
        return fmt.Errorf("failed to get wind speed: %w", err)
    }

    fmt.Printf("Average wind speed: %.2f m/s\n", windSpeed)

    // Classify wind resource
    var classification string
    switch {
    case windSpeed < 4.0:
        classification = "Poor"
    case windSpeed < 6.0:
        classification = "Marginal"
    case windSpeed < 7.5:
        classification = "Good"
    default:
        classification = "Excellent"
    }
    fmt.Printf("Wind resource: %s\n", classification)

    // Get Weibull parameters
    params, err := windService.GetWeibullParameters(ctx, coords)
    if err != nil {
        return fmt.Errorf("failed to get Weibull parameters: %w", err)
    }

    if params != nil {
        fmt.Printf("Weibull k: %.2f (shape)\n", params.K)
        fmt.Printf("Weibull c: %.2f (scale)\n", params.C)
        
        // Estimate capacity factor
        var cf float64
        if windSpeed < 5.0 {
            cf = 0.20
        } else if windSpeed < 7.0 {
            cf = 0.30
        } else {
            cf = 0.40
        }
        fmt.Printf("Estimated capacity factor: %.2f\n", cf)
    }

    return nil
}
```

## Future Enhancements

1. **Multiple Data Sources**: Support for NREL Wind Toolkit, Global Wind Atlas
2. **Height Adjustment**: Fetch data at multiple heights (10m, 50m, 100m)
3. **Hourly Data**: Use hourly data for better Weibull estimation
4. **Persistent Cache**: Database-backed cache for long-term storage
5. **Wind Rose**: Directional wind speed distribution
6. **Turbulence Intensity**: Additional parameter for turbine selection

## References

- [NASA POWER API Documentation](https://power.larc.nasa.gov/docs/)
- [NREL Wind Toolkit](https://www.nrel.gov/grid/wind-toolkit.html)
- [Global Wind Atlas](https://globalwindatlas.info/)
- [Weibull Distribution for Wind Energy](https://en.wikipedia.org/wiki/Weibull_distribution)

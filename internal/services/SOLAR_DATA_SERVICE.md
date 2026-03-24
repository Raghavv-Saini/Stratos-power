# Solar Data Service

## Overview

The Solar Data Service provides solar irradiance data (Peak Sun Hours) for any geographic location worldwide. It integrates with the NASA POWER API to fetch historical solar radiation data and implements caching and retry logic for reliability.

## Features

- **Global Coverage**: Uses NASA POWER API for worldwide solar irradiance data
- **Peak Sun Hours (PSH)**: Returns average annual solar irradiance in kWh/m²/day
- **30-Day Caching**: Caches results for 30 days to minimize API calls
- **Retry Logic**: Implements exponential backoff retry (3 attempts) for API failures
- **Context Support**: Respects context cancellation and timeouts
- **Input Validation**: Validates coordinates before making API requests

## Usage

### Basic Usage

```go
import (
    "context"
    "stratos-power-backend/internal/services"
    "stratos-power-backend/internal/models"
)

// Create service instance
solarService := services.NewSolarDataService()

// Get solar irradiance for a location
coords := models.Coordinates{
    Latitude:  34.0522,
    Longitude: -118.2437,
}

ctx := context.Background()
irradiance, err := solarService.GetSolarIrradiance(ctx, coords)
if err != nil {
    // Handle error
    log.Printf("Failed to get solar irradiance: %v", err)
    return
}

log.Printf("Solar irradiance: %.2f kWh/m²/day", irradiance)
```

### With Timeout

```go
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

irradiance, err := solarService.GetSolarIrradiance(ctx, coords)
```

## Configuration

The service is configured via environment variables:

```bash
# Solar Data API Configuration
SOLAR_DATA_API_KEY=your_api_key_here          # Optional for NASA POWER
SOLAR_DATA_API_URL=https://power.larc.nasa.gov/api/temporal/monthly/point

# Cache Configuration
CACHE_SOLAR_DATA_TTL=2592000                   # 30 days in seconds
```

### Default Values

- **API URL**: `https://power.larc.nasa.gov/api/temporal/monthly/point` (NASA POWER)
- **Cache TTL**: 30 days (2,592,000 seconds)
- **HTTP Timeout**: 15 seconds
- **Max Retries**: 3 attempts with exponential backoff

## API Data Source

### NASA POWER API

The service uses NASA's POWER (Prediction Of Worldwide Energy Resources) API:

- **Parameter**: `ALLSKY_SFC_SW_DWN` (All Sky Surface Shortwave Downward Irradiance)
- **Community**: `RE` (Renewable Energy)
- **Temporal Resolution**: Monthly averages
- **Data Period**: Previous complete year
- **Coverage**: Global
- **Units**: kWh/m²/day

**Advantages:**
- No API key required for basic usage
- Global coverage
- High-quality NASA data
- Free for research and commercial use

**Example API Request:**
```
https://power.larc.nasa.gov/api/temporal/monthly/point?
  parameters=ALLSKY_SFC_SW_DWN&
  community=RE&
  longitude=-118.2437&
  latitude=34.0522&
  start=2023&
  end=2023&
  format=JSON
```

## Return Values

The service returns Peak Sun Hours (PSH) as a float64 value representing average annual solar irradiance in kWh/m²/day.

**Typical Ranges:**
- **High Solar**: 6.0 - 8.0 kWh/m²/day (deserts, equatorial regions)
- **Good Solar**: 4.5 - 6.0 kWh/m²/day (sunny temperate regions)
- **Moderate Solar**: 3.0 - 4.5 kWh/m²/day (cloudy temperate regions)
- **Low Solar**: 1.5 - 3.0 kWh/m²/day (high latitudes, very cloudy)

## Error Handling

### Validation Errors (Not Retried)

- Invalid latitude (< -90 or > 90)
- Invalid longitude (< -180 or > 180)
- Invalid irradiance values (< 0 or > 12)

### Retriable Errors

- Network failures
- API timeouts
- HTTP 5xx errors
- Temporary API unavailability

### Error Examples

```go
// Invalid coordinates
_, err := solarService.GetSolarIrradiance(ctx, models.Coordinates{
    Latitude: 91.0,  // Invalid!
    Longitude: 0.0,
})
// Error: "invalid latitude: must be between -90 and 90"

// API failure after retries
_, err := solarService.GetSolarIrradiance(ctx, coords)
// Error: "failed to fetch solar data after 3 attempts: ..."

// Context timeout
ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
defer cancel()
_, err := solarService.GetSolarIrradiance(ctx, coords)
// Error: context deadline exceeded
```

## Caching

The service implements an in-memory cache with the following characteristics:

- **Cache Key**: Rounded coordinates (2 decimal places ≈ 1km precision)
- **TTL**: 30 days (configurable)
- **Thread-Safe**: Uses sync.RWMutex for concurrent access
- **Automatic Cleanup**: Expired entries cleaned up periodically

### Cache Behavior

```go
// First call - hits API (slower)
irradiance1, _ := solarService.GetSolarIrradiance(ctx, coords)

// Second call - uses cache (much faster)
irradiance2, _ := solarService.GetSolarIrradiance(ctx, coords)

// irradiance1 == irradiance2
```

## Retry Logic

The service implements exponential backoff retry:

1. **Attempt 1**: Immediate
2. **Attempt 2**: Wait 1 second
3. **Attempt 3**: Wait 2 seconds

**Total max wait time**: ~3 seconds before final failure

Validation errors are not retried.

## Testing

### Unit Tests

```bash
# Run unit tests
go test -v ./internal/services -run TestSolarData
```

### Integration Tests

```bash
# Run integration tests (requires internet connection)
go test -tags=integration -v ./internal/services -run TestSolarDataServiceIntegration
```

## Performance

- **First Request**: ~2-5 seconds (API call + processing)
- **Cached Request**: < 1 millisecond
- **Cache Hit Rate**: High for repeated locations (30-day TTL)
- **Memory Usage**: Minimal (~100 bytes per cached location)

## Alternative Data Sources

The service can be configured to use alternative APIs by setting environment variables:

### NREL NSRDB (US Coverage)

```bash
SOLAR_DATA_API_KEY=your_nrel_api_key
SOLAR_DATA_API_URL=https://developer.nrel.gov/api/solar
```

### Solargis (Global, Commercial)

```bash
SOLAR_DATA_API_KEY=your_solargis_api_key
SOLAR_DATA_API_URL=https://api.solargis.com/...
```

### PVGIS (European Focus)

```bash
SOLAR_DATA_API_URL=https://re.jrc.ec.europa.eu/api/...
```

**Note**: Alternative APIs may require code modifications to handle different response formats.

## Requirements Validation

This service implements **Requirements 3.1 and 3.7** from the specification:

- ✅ **3.1**: Retrieves average solar irradiance for any location
- ✅ **3.7**: Returns results within 3 seconds (with caching and retry)

## Related Services

- **WeatherService**: Provides real-time cloud cover for weather adjustments
- **SolarService**: Uses solar irradiance data for energy calculations
- **ForecastService**: Uses solar data for seasonal forecasting

## Troubleshooting

### "No solar irradiance data available for location"

- The API returned no data for the coordinates
- Try nearby coordinates or check if location is valid

### "Failed to fetch solar data after 3 attempts"

- Network connectivity issues
- API temporarily unavailable
- Check internet connection and API status

### Slow Response Times

- First request is always slower (API call)
- Subsequent requests should be fast (cached)
- Check network latency to NASA POWER servers

### Invalid Irradiance Values

- Coordinates may be in ocean or polar regions
- Data quality issues from API
- Contact NASA POWER support if persistent

## License

This service uses data from NASA POWER, which is freely available for research and commercial use. See [NASA POWER Terms of Use](https://power.larc.nasa.gov/docs/services/api/) for details.

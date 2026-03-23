# Stratos Power Backend

Go-based backend API for renewable energy estimation.

## Setup

### Environment Variables

1. Copy the example environment file:
   ```bash
   cp .env.example .env
   ```

2. Configure the following required variables in `.env`:

   **Database Configuration:**
   - `DB_HOST` - PostgreSQL host (default: localhost)
   - `DB_PORT` - PostgreSQL port (default: 5432)
   - `DB_USER` - Database user
   - `DB_PASSWORD` - Database password
   - `DB_NAME` - Database name (default: stratos_power)
   - `DB_SSLMODE` - SSL mode (default: disable for local development)

   **Server Configuration:**
   - `SERVER_PORT` - API server port (default: 8080)

   **External API Keys:**
   - `GOOGLE_MAPS_API_KEY` - Google Maps Geocoding API key
   - `WEATHER_API_KEY` - Weather API key (OpenWeatherMap, WeatherAPI.com, etc.)
   - `WEATHER_API_URL` - Weather API base URL
   - `SOLAR_DATA_API_KEY` - Solar irradiance data API key (NREL, NASA POWER, etc.)
   - `SOLAR_DATA_API_URL` - Solar data API base URL
   - `WIND_DATA_API_KEY` - Wind speed data API key (NREL, NASA POWER, etc.)
   - `WIND_DATA_API_URL` - Wind data API base URL

   **Cache Configuration:**
   - `CACHE_GEOCODING_TTL` - Geocoding cache TTL in seconds (default: 86400 = 24 hours)
   - `CACHE_WEATHER_TTL` - Weather data cache TTL in seconds (default: 900 = 15 minutes)
   - `CACHE_SOLAR_DATA_TTL` - Solar data cache TTL in seconds (default: 2592000 = 30 days)
   - `CACHE_WIND_DATA_TTL` - Wind data cache TTL in seconds (default: 2592000 = 30 days)

### Database Setup

See [database/SETUP.md](database/SETUP.md) for database setup instructions.

### Running the Server

```bash
go run cmd/server/main.go
```

The API will be available at `http://localhost:8080`.

## API Endpoints

- `GET /api/energy` - Get energy estimates for a location
- `POST /api/locations` - Save a location
- `GET /api/locations` - Get all saved locations
- `DELETE /api/locations/:id` - Delete a saved location
- `POST /api/roi` - Calculate ROI metrics

## External API Requirements

### Google Maps API
- Enable Geocoding API
- Enable Maps JavaScript API (for frontend)
- Get API key from: https://console.cloud.google.com/

### Weather API Options
- **OpenWeatherMap**: https://openweathermap.org/api
- **WeatherAPI.com**: https://www.weatherapi.com/
- Required data: cloud cover, wind speed, temperature

### Solar Data API Options
- **NREL NSRDB**: https://nsrdb.nrel.gov/ (US coverage)
- **NASA POWER**: https://power.larc.nasa.gov/ (Global coverage)
- **Solargis**: https://solargis.com/ (Global, commercial)
- **PVGIS**: https://re.jrc.ec.europa.eu/pvgis/ (European focus)
- Required data: Peak Sun Hours (PSH), solar irradiance

### Wind Data API Options
- **NREL Wind Toolkit**: https://www.nrel.gov/grid/wind-toolkit.html (US coverage)
- **NASA POWER**: https://power.larc.nasa.gov/ (Global coverage)
- **Global Wind Atlas**: https://globalwindatlas.info/ (Global)
- Required data: Average wind speed, Weibull parameters (optional)

## Development

### Project Structure

```
backend/
├── cmd/
│   └── server/          # Application entry point
├── internal/
│   ├── controllers/     # HTTP handlers
│   ├── routes/          # Route definitions
│   ├── models/          # Data models
│   ├── services/        # Business logic
│   └── database/        # Database operations
├── .env.example         # Example environment variables
└── README.md           # This file
```

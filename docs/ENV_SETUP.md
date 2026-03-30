# Environment Setup Guide

This guide walks you through setting up all required API keys and environment variables for the Stratos Power renewable energy estimator.

## Overview

The application uses the following external services:

1. **OpenWeatherMap** - Real-time weather data (cloud cover, wind speed)
2. **NREL Solar Resource API** - Historical solar irradiance data
3. **NASA POWER API** - Historical wind speed data (no key required)
4. **Nominatim/OpenStreetMap** - Geocoding (no key required)

## Step-by-Step Setup

### 1. OpenWeatherMap API (Required)

**Purpose**: Real-time cloud cover and wind speed for weather adjustments

**Sign up**: https://openweathermap.org/api

**Steps**:
1. Click "Sign Up" and create a free account
2. Verify your email address
3. Go to "API keys" section in your account dashboard
4. Copy your default API key (or create a new one)
5. Add to `backend/.env`:
   ```bash
   WEATHER_API_KEY=your_openweathermap_key_here
   WEATHER_API_URL=https://api.openweathermap.org/data/2.5
   ```

**Free Tier Limits**:
- 1,000 API calls per day
- 60 calls per minute
- More than enough for development and testing

---

### 2. NREL Solar Resource API (Required)

**Purpose**: Historical solar irradiance data (Peak Sun Hours)

**Sign up**: https://developer.nrel.gov/signup/

**Steps**:
1. Fill out the simple registration form (name and email only)
2. You'll receive your API key instantly via email
3. Add to `backend/.env`:
   ```bash
   SOLAR_DATA_API_KEY=your_nrel_key_here
   SOLAR_DATA_API_URL=https://developer.nrel.gov/api/solar/solar_resource/v1.json
   ```

**Free Tier Limits**:
- 1,000 requests per hour
- No credit card required
- Same key works for all NREL APIs

---

### 3. NASA POWER Wind API (No Key Required)

**Purpose**: Historical wind speed data

**Setup**:
```bash
WIND_DATA_API_KEY=
WIND_DATA_API_URL=https://power.larc.nasa.gov/api/temporal/monthly/point
```

**Notes**:
- Completely free, no registration needed
- Global coverage
- High-quality NASA satellite data
- No rate limits for reasonable usage

---

### 4. Nominatim Geocoding (No Key Required)

**Purpose**: Convert addresses to coordinates and vice versa

**Setup**: No configuration needed! The application uses OpenStreetMap's Nominatim service.

**Usage Policy**:
- Maximum 1 request per second
- The application implements this automatically with caching

---

## Complete Configuration Files

### Backend Configuration (`backend/.env`)

Create this file by copying `backend/.env.example`:

```bash
cd backend
cp .env.example .env
```

Then edit `backend/.env` with your actual API keys:

```bash
# Server Configuration
SERVER_PORT=8080

# Weather API Configuration (OpenWeatherMap)
WEATHER_API_KEY=your_openweathermap_key_here
WEATHER_API_URL=https://api.openweathermap.org/data/2.5

# Solar Data API Configuration (NREL)
SOLAR_DATA_API_KEY=your_nrel_key_here
SOLAR_DATA_API_URL=https://developer.nrel.gov/api/solar/solar_resource/v1.json

# Wind Data API Configuration (NASA POWER - no key needed)
WIND_DATA_API_KEY=
WIND_DATA_API_URL=https://power.larc.nasa.gov/api/temporal/monthly/point

# In-Memory Cache Configuration
CACHE_GEOCODING_TTL=86400        # 24 hours in seconds
CACHE_WEATHER_TTL=900            # 15 minutes in seconds
CACHE_SOLAR_DATA_TTL=2592000     # 30 days in seconds
CACHE_WIND_DATA_TTL=2592000      # 30 days in seconds
```

### Frontend Configuration (`frontend/.env.local`)

Create this file by copying `frontend/.env.example`:

```bash
cd frontend
cp .env.example .env.local
```

Default configuration (should work as-is for local development):

```bash
# Backend API Configuration
NEXT_PUBLIC_API_URL=http://localhost:8080
```

---

## Verification

### Test Backend APIs

After setting up your environment variables, test each API:

```bash
# Start the backend
go run cmd/server/main.go

# In another terminal, test the endpoints:

# 1. Health check
curl http://localhost:8080/health

# 2. Energy estimate (tests all APIs)
curl "http://localhost:8080/api/energy?lat=40.7128&lng=-74.0060"

# 3. ROI calculation
curl -X POST http://localhost:8080/api/roi \
  -H "Content-Type: application/json" \
  -d '{"monthly_energy_output": 583.33, "installation_cost": 15000, "electricity_rate": 0.12}'
```

### Expected Results

If everything is configured correctly:

1. **Health check**: `{"status":"ok"}`
2. **Energy estimate**: JSON with solar/wind data, forecasts, and recommendations
3. **ROI calculation**: JSON with payback period and savings

### Common Issues

**"context deadline exceeded"**
- Check your internet connection
- Verify API keys are correct
- Check if APIs are accessible from your network

**"API returned status 401"**
- Invalid API key
- Double-check you copied the key correctly

**"API returned status 429"**
- Rate limit exceeded
- Wait a few minutes and try again
- For OpenWeatherMap, you may need to wait for key activation (can take a few minutes after signup)

---

## Cost Summary

All services used in this application have generous free tiers:

| Service | Cost | Free Tier | Sufficient For |
|---------|------|-----------|----------------|
| OpenWeatherMap | Free | 1,000 calls/day | Development + Light Production |
| NREL Solar API | Free | 1,000 calls/hour | All use cases |
| NASA POWER Wind | Free | Unlimited* | All use cases |
| Nominatim Geocoding | Free | 1 req/sec | All use cases |

*Reasonable usage expected

**Total Monthly Cost**: $0 for development and testing

---

## Production Considerations

For production deployment:

1. **API Key Security**:
   - Never commit `.env` files to version control
   - Use environment variables or secret management services
   - Rotate keys periodically

2. **Rate Limiting**:
   - Implement caching (already built-in)
   - Consider upgrading to paid tiers for high traffic
   - Monitor API usage

3. **Fallback Strategies**:
   - The application already handles API failures gracefully
   - Weather data falls back to historical averages
   - Errors are displayed to users with retry options

---

## Support

If you encounter issues:

1. **OpenWeatherMap**: https://openweathermap.org/faq
2. **NREL**: https://developer.nrel.gov/docs/
3. **NASA POWER**: https://power.larc.nasa.gov/docs/
4. **Nominatim**: https://nominatim.org/release-docs/latest/

For application-specific issues, check the logs in your terminal where the backend is running.

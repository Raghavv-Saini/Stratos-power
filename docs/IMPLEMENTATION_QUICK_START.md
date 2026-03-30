# Implementation Quick Start Guide

This guide helps you get the Stratos Power renewable energy estimator running quickly.

## Prerequisites

- Go 1.26+ installed
- Node.js 20+ installed
- API keys (see [ENV_SETUP.md](./ENV_SETUP.md) for details):
  - OpenWeatherMap API key
  - NREL API key

## Quick Start (5 minutes)

### 1. Clone and Setup

```bash
# Navigate to project directory
cd ~/Documents/Stratos-Power

# Install Go dependencies
go mod download

# Install frontend dependencies
cd frontend
npm install
cd ..
```

### 2. Configure Environment Variables

```bash
# Backend configuration
cd backend
cp .env.example .env
# Edit .env and add your API keys:
# - WEATHER_API_KEY (from OpenWeatherMap)
# - SOLAR_DATA_API_KEY (from NREL)
cd ..

# Frontend configuration (default should work)
cd frontend
cp .env.example .env.local
cd ..
```

### 3. Start the Application

**Terminal 1 - Backend**:
```bash
go run cmd/server/main.go
```

Wait for: `Starting Stratos Power API server on :8080`

**Terminal 2 - Frontend**:
```bash
cd frontend
npm run dev
```

Wait for: `Local: http://localhost:3000`

### 4. Open in Browser

Navigate to: **http://localhost:3000**

## Testing the Application

### Basic Test Flow

1. **Search for a location**: Type "New York" in the search box
2. **Or click on the map**: Click anywhere to select coordinates
3. **View results**: See solar/wind estimates, forecasts, and recommendations
4. **Adjust parameters** (optional): Modify panel area, turbine size, etc.
5. **Calculate ROI**: Enter installation cost and electricity rate

### Test Locations

Try these locations to see different results:

```bash
# High solar potential
Phoenix, AZ (33.4484, -112.0740)

# High wind potential  
Chicago, IL (41.8781, -87.6298)

# Moderate renewable potential
New York, NY (40.7128, -74.0060)

# Low renewable potential
Seattle, WA (47.6062, -122.3321)
```

## API Testing (Optional)

Test the backend APIs directly:

```bash
# Health check
curl http://localhost:8080/health

# Energy estimate for NYC
curl "http://localhost:8080/api/energy?lat=40.7128&lng=-74.0060"

# ROI calculation
curl -X POST http://localhost:8080/api/roi \
  -H "Content-Type: application/json" \
  -d '{
    "monthly_energy_output": 583.33,
    "installation_cost": 15000,
    "electricity_rate": 0.12
  }'
```

## Project Structure

```
stratos-power/
├── cmd/server/main.go          # Backend entry point
├── backend/
│   ├── controllers/            # HTTP request handlers
│   ├── models/                 # Data structures
│   ├── routes/                 # API route definitions
│   └── services/               # Business logic & API integrations
├── frontend/
│   ├── app/                    # Next.js pages
│   ├── components/             # React components
│   ├── lib/                    # API client & utilities
│   └── types/                  # TypeScript types
└── .kiro/specs/                # Requirements & design docs
```

## Key Features Implemented

✅ **Location Selection**
- Address search with autocomplete
- Interactive map with click-to-select
- Reverse geocoding for coordinates

✅ **Energy Calculations**
- Solar energy estimation using NREL data
- Wind energy estimation using NASA POWER data
- Real-time weather adjustments
- 12-month seasonal forecasts

✅ **Optimization**
- Optimal solar panel tilt and orientation
- Equipment sizing recommendations
- Performance improvement estimates

✅ **Financial Analysis**
- ROI calculation with payback period
- Monthly and annual savings estimates
- Installation cost analysis

✅ **Data Transparency**
- All calculation assumptions displayed
- Data sources and timestamps shown
- Confidence levels indicated

## Removed Features (Simplified MVP)

The following features were removed to simplify deployment:

❌ Database persistence (no saved locations)
❌ User accounts and authentication
❌ Location comparison feature
❌ Historical analysis tracking

All data is calculated in real-time with in-memory caching only.

## Development Commands

### Backend

```bash
# Run tests
go test ./...

# Run specific service tests
go test ./backend/services/...

# Build binary
go build -o bin/server cmd/server/main.go

# Run binary
./bin/server
```

### Frontend

```bash
cd frontend

# Development server
npm run dev

# Production build
npm run build

# Start production server
npm start

# Run linter
npm run lint

# Run tests
npm test
```

## Troubleshooting

### Backend won't start

**Error**: `context deadline exceeded`
- Check your API keys in `backend/.env`
- Verify internet connection
- Wait a few minutes if you just created API keys

**Error**: `port 8080 already in use`
- Stop any other process using port 8080
- Or change `SERVER_PORT` in `backend/.env`

### Frontend won't start

**Error**: `EADDRINUSE: address already in use :::3000`
- Stop any other process using port 3000
- Or run on different port: `npm run dev -- -p 3001`

**Error**: `Cannot connect to backend`
- Ensure backend is running on port 8080
- Check `NEXT_PUBLIC_API_URL` in `frontend/.env.local`

### API Errors

**"Failed to calculate solar energy"**
- Verify `SOLAR_DATA_API_KEY` is correct
- Check `SOLAR_DATA_API_URL` matches: `https://developer.nrel.gov/api/solar/solar_resource/v1.json`

**"Failed to calculate wind energy"**
- Check `WIND_DATA_API_URL` matches: `https://power.larc.nasa.gov/api/temporal/monthly/point`
- No API key needed for NASA POWER

**"Weather data unavailable"**
- Verify `WEATHER_API_KEY` is correct
- Application will fall back to historical data

## Next Steps

1. **Read the documentation**:
   - [Requirements](./.kiro/specs/renewable-energy-estimator/requirements.md)
   - [Design Document](./.kiro/specs/renewable-energy-estimator/design.md)
   - [Implementation Tasks](./.kiro/specs/renewable-energy-estimator/tasks.md)

2. **Explore the code**:
   - Backend services in `backend/services/`
   - Frontend components in `frontend/components/`
   - API client in `frontend/lib/api.ts`

3. **Run tests**:
   - Backend: `go test ./...`
   - Frontend: `cd frontend && npm test`

4. **Deploy** (optional):
   - See deployment documentation (coming soon)
   - Consider Docker containerization
   - Set up production environment variables

## Support

For issues or questions:
1. Check the logs in your terminal
2. Review the [ENV_SETUP.md](./ENV_SETUP.md) guide
3. Verify all API keys are configured correctly
4. Check the browser console for frontend errors

## Success Indicators

You'll know everything is working when:

✅ Backend shows: `Starting Stratos Power API server on :8080`
✅ Frontend shows: `Local: http://localhost:3000`
✅ Browser loads the application without errors
✅ Searching for a location returns energy estimates
✅ Map is interactive and clickable
✅ ROI calculator shows payback period

Happy coding! 🚀

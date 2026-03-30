# Stratos Power - Renewable Energy Estimator

A web-based platform for evaluating solar and wind energy potential at any geographic location. The system provides energy output estimates, financial analysis, weather-adjusted forecasting, and optimization recommendations.

## Architecture

- **Frontend**: Next.js 16 with TypeScript and Tailwind CSS
- **Backend**: Go 1.26+ with Gorilla Mux
- **Storage**: In-memory caching (no database required)
- **APIs**: NREL Solar API, NASA POWER Wind API, OpenWeatherMap, Nominatim Geocoding

## Project Structure

```
stratos-power/
├── frontend/           # Next.js frontend application
│   ├── app/           # Next.js App Router pages
│   ├── components/    # React components
│   ├── lib/           # Utilities and API clients
│   └── types/         # TypeScript type definitions
│
├── backend/           # Go backend services
│   ├── controllers/   # HTTP handlers
│   ├── models/        # Data structures
│   ├── routes/        # API routes
│   └── services/      # Business logic & external API integrations
│
├── cmd/
│   └── server/        # Application entry point (main.go)
│
└── bin/               # Compiled binaries
```

## Getting Started

### Prerequisites

- Go 1.26+
- Node.js 20+
- API Keys:
  - OpenWeatherMap API key (free tier: 1,000 calls/day)
  - NREL API key (free tier: 1,000 requests/hour)
  - NASA POWER API (no key required)
  - Nominatim/OpenStreetMap (no key required)

### Backend Setup

1. Install Go dependencies:
```bash
go mod download
```

2. Create `backend/.env` file:
```bash
cd backend
cp .env.example .env
# Edit .env with your API keys:
# - WEATHER_API_KEY (OpenWeatherMap)
# - SOLAR_DATA_API_KEY (NREL)
# - WIND_DATA_API_KEY (leave empty for NASA POWER)
```

3. Run the backend:
```bash
cd ..
go run cmd/server/main.go
```

The API will be available at `http://localhost:8080`

### Frontend Setup

1. Navigate to frontend directory:
```bash
cd frontend
```

2. Install dependencies:
```bash
npm install
```

3. Create `.env.local` file:
```bash
cp .env.example .env.local
# Default configuration should work for local development
```

4. Run the development server:
```bash
npm run dev
```

The frontend will be available at `http://localhost:3000`

## Features

### Core Features
- **Location Selection**: Search by address or click on interactive map
- **Energy Estimation**: Calculate solar and wind energy potential using real data
- **Weather Adjustments**: Real-time cloud cover and wind speed adjustments
- **12-Month Forecasting**: Seasonal energy output predictions
- **ROI Analysis**: Payback period and savings calculations
- **Optimization Recommendations**: Optimal tilt angles, orientations, and equipment sizing

### Data Sources
- **Solar Data**: NREL Solar Resource API (historical irradiance data)
- **Wind Data**: NASA POWER API (historical wind speed data)
- **Weather**: OpenWeatherMap (real-time cloud cover and wind speed)
- **Geocoding**: Nominatim/OpenStreetMap (address ↔ coordinates)

### Removed Features (Simplified MVP)
- ~~Database persistence~~ - No saved locations (in-memory only)
- ~~Location comparison~~ - Single location analysis only
- ~~User accounts~~ - No authentication required

## API Endpoints

- `GET /health` - Health check endpoint
- `GET /api/energy` - Get energy estimates for coordinates
  - Query params: `lat`, `lng`, `solar_area`, `solar_efficiency`, `wind_diameter`, `wind_height`, etc.
- `POST /api/roi` - Calculate ROI metrics
  - Body: `monthly_energy_output`, `installation_cost`, `electricity_rate`

## Development

### Backend Development

```bash
# Run all tests
go test ./...

# Run specific service tests
go test ./backend/services/...

# Run with verbose output
go test -v ./...

# Build binary
go build -o bin/server cmd/server/main.go

# Run binary
./bin/server
```

### Frontend Development

```bash
cd frontend

# Run linter
npm run lint

# Run tests
npm test

# Build for production
npm run build

# Start production server
npm start
```

## Configuration

### Backend Environment Variables

See `backend/.env.example` for all configuration options:

- `SERVER_PORT` - Backend server port (default: 8080)
- `WEATHER_API_KEY` - OpenWeatherMap API key
- `WEATHER_API_URL` - Weather API endpoint
- `SOLAR_DATA_API_KEY` - NREL API key
- `SOLAR_DATA_API_URL` - NREL Solar Resource API endpoint
- `WIND_DATA_API_URL` - NASA POWER API endpoint (no key needed)
- Cache TTL settings for geocoding, weather, solar, and wind data

### Frontend Environment Variables

See `frontend/.env.example` for configuration:

- `NEXT_PUBLIC_API_URL` - Backend API URL (default: http://localhost:8080)

## Documentation

### Getting Started
- [Quick Start Guide](./docs/IMPLEMENTATION_QUICK_START.md) - Get up and running in 5 minutes
- [Environment Setup](./docs/ENV_SETUP.md) - API keys and configuration

### Architecture & Design
- [Architecture Changes](./docs/ARCHITECTURE_CHANGES.md) - Major decisions and rationale
- [Caching System](./docs/CACHING_EXPLAINED.md) - How caching works in detail
- [Requirements Document](./.kiro/specs/renewable-energy-estimator/requirements.md)
- [Design Document](./.kiro/specs/renewable-energy-estimator/design.md)
- [Implementation Tasks](./.kiro/specs/renewable-energy-estimator/tasks.md)

### Component Documentation
- [Frontend README](./frontend/README.md)
- [Backend README](./backend/README.md)
- [Solar Data Service](./backend/services/SOLAR_DATA_SERVICE.md)
- [Wind Data Service](./backend/services/WIND_DATA_SERVICE.md)

## Testing

The application is fully functional and can be tested by:

1. Starting both backend and frontend servers
2. Opening http://localhost:3000 in your browser
3. Searching for a location or clicking on the map
4. Viewing energy estimates, forecasts, and recommendations
5. Calculating ROI with custom parameters

Example test locations:
- **High Solar**: Phoenix, AZ (33.4484, -112.0740)
- **High Wind**: Chicago, IL (41.8781, -87.6298)
- **Moderate**: New York, NY (40.7128, -74.0060)

## License

Proprietary - All rights reserved

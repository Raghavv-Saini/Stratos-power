# Stratos Power - Renewable Energy Estimator

A web-based platform for evaluating solar and wind energy potential at any geographic location. The system provides energy output estimates, financial analysis, weather-adjusted forecasting, and location comparison capabilities.

## Architecture

- **Frontend**: Next.js 16 with TypeScript and Tailwind CSS
- **Backend**: Go 1.26+ with Gorilla Mux
- **Database**: PostgreSQL (production) / SQLite (development)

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
│   ├── database/      # Database layer
│   ├── models/        # Data structures
│   ├── routes/        # API routes
│   └── services/      # Business logic
│
├── cmd/
│   └── server/        # Application entry point
│
├── pkg/               # Public packages (if needed)
│
└── bin/               # Compiled binaries
```

## Getting Started

### Prerequisites

- Go 1.26+
- Node.js 20+
- PostgreSQL (or SQLite for development)
- Google Maps API key
- Weather API credentials

### Backend Setup

1. Install Go dependencies:
```bash
go mod download
```

2. Create `.env` file:
```bash
cp .env.example .env
# Edit .env with your API keys
```

3. Run the backend:
```bash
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
# Edit .env.local with your configuration
```

4. Run the development server:
```bash
npm run dev
```

The frontend will be available at `http://localhost:3000`

## Features

- **Location Selection**: Search or click on map to select locations
- **Energy Estimation**: Calculate solar and wind energy potential
- **Weather Adjustments**: Real-time weather-adjusted estimates
- **Forecasting**: 12-month energy output predictions
- **ROI Analysis**: Financial viability calculations
- **Optimization**: Equipment configuration recommendations
- **Comparison**: Side-by-side location analysis
- **Persistence**: Save and manage multiple locations

## API Endpoints

- `GET /api/energy` - Get energy estimates for a location
- `POST /api/locations` - Save a location
- `GET /api/locations` - List saved locations
- `DELETE /api/locations/:id` - Delete a location
- `POST /api/roi` - Calculate ROI metrics

## Development

### Backend Development

```bash
# Run tests
go test ./...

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

# Build for production
npm run build

# Start production server
npm start
```

## Documentation

- [Frontend README](./frontend/README.md)
- [Backend README](./backend/README.md)
- [Requirements Document](./.kiro/specs/renewable-energy-estimator/requirements.md)
- [Design Document](./.kiro/specs/renewable-energy-estimator/design.md)
- [Implementation Tasks](./.kiro/specs/renewable-energy-estimator/tasks.md)

## License

Proprietary - All rights reserved

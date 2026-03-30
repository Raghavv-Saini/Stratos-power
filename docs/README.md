# Stratos Power Documentation

This directory contains all project documentation for the Stratos Power renewable energy estimator.

## Quick Navigation

### 🚀 Getting Started

- **[Quick Start Guide](./IMPLEMENTATION_QUICK_START.md)** - Get the application running in 5 minutes
- **[Environment Setup](./ENV_SETUP.md)** - Complete guide to API keys and configuration

### 🏗️ Architecture & Design

- **[Architecture Changes](./ARCHITECTURE_CHANGES.md)** - Major architectural decisions and rationale
- **[Caching System](./CACHING_EXPLAINED.md)** - Detailed explanation of the caching implementation

### 📋 Specifications

Located in `.kiro/specs/renewable-energy-estimator/`:
- **[Requirements](../.kiro/specs/renewable-energy-estimator/requirements.md)** - Functional and non-functional requirements
- **[Design Document](../.kiro/specs/renewable-energy-estimator/design.md)** - System design and architecture
- **[Implementation Tasks](../.kiro/specs/renewable-energy-estimator/tasks.md)** - Task breakdown and progress

### 🔧 Component Documentation

- **[Frontend README](../frontend/README.md)** - Frontend setup and development
- **[Backend README](../backend/README.md)** - Backend setup and development
- **[Solar Data Service](../backend/services/SOLAR_DATA_SERVICE.md)** - NREL Solar API integration
- **[Wind Data Service](../backend/services/WIND_DATA_SERVICE.md)** - NASA POWER Wind API integration

## Documentation Overview

### Quick Start Guide
**File**: `IMPLEMENTATION_QUICK_START.md`

Get the application running quickly with:
- Prerequisites checklist
- 5-minute setup instructions
- Testing procedures
- Troubleshooting common issues

**Start here if**: You want to run the application immediately

---

### Environment Setup
**File**: `ENV_SETUP.md`

Complete guide to configuring external APIs:
- OpenWeatherMap API setup
- NREL Solar API setup
- NASA POWER Wind API (no key needed)
- Nominatim Geocoding (no key needed)
- Configuration verification

**Start here if**: You need to set up API keys

---

### Architecture Changes
**File**: `ARCHITECTURE_CHANGES.md`

Documents major architectural decisions:
- Database removal rationale
- API selection changes
- Caching strategy
- Technology stack
- Future enhancements

**Start here if**: You want to understand why things are built this way

---

### Caching System
**File**: `CACHING_EXPLAINED.md`

Deep dive into the caching implementation:
- 4 separate caches (geocoding, weather, solar, wind)
- Thread safety with RWMutex
- TTL configuration
- Performance metrics
- Memory usage

**Start here if**: You want to understand how caching works

---

## Project Structure

```
stratos-power/
├── docs/                           # 📚 This directory
│   ├── README.md                   # This file
│   ├── IMPLEMENTATION_QUICK_START.md
│   ├── ENV_SETUP.md
│   ├── ARCHITECTURE_CHANGES.md
│   └── CACHING_EXPLAINED.md
│
├── .kiro/specs/                    # 📋 Specifications
│   └── renewable-energy-estimator/
│       ├── requirements.md
│       ├── design.md
│       └── tasks.md
│
├── frontend/                       # ⚛️ Next.js Frontend
│   ├── README.md
│   ├── app/
│   ├── components/
│   └── lib/
│
├── backend/                        # 🔧 Go Backend
│   ├── README.md
│   ├── controllers/
│   ├── models/
│   ├── routes/
│   └── services/
│       ├── SOLAR_DATA_SERVICE.md
│       └── WIND_DATA_SERVICE.md
│
└── README.md                       # 📖 Main README
```

## Key Concepts

### APIs Used
1. **NREL Solar Resource API** - Historical solar irradiance data
2. **NASA POWER API** - Historical wind speed data
3. **OpenWeatherMap API** - Real-time weather data
4. **Nominatim/OpenStreetMap** - Geocoding services

### Architecture Highlights
- **No Database** - Simplified deployment with in-memory caching only
- **Stateless Backend** - Easy horizontal scaling
- **React Query** - Frontend state management
- **Thread-Safe Caching** - High-performance data caching

### Technology Stack
- **Backend**: Go 1.26+ with Gorilla Mux
- **Frontend**: Next.js 16 with TypeScript
- **Styling**: Tailwind CSS
- **Maps**: Leaflet (OpenStreetMap)
- **Charts**: Recharts

## Development Workflow

### 1. Initial Setup
```bash
# Read the Quick Start Guide
cat docs/IMPLEMENTATION_QUICK_START.md

# Set up API keys
cat docs/ENV_SETUP.md
```

### 2. Understanding the System
```bash
# Learn about architecture decisions
cat docs/ARCHITECTURE_CHANGES.md

# Understand caching
cat docs/CACHING_EXPLAINED.md
```

### 3. Development
```bash
# Backend development
cd backend && go test ./...

# Frontend development
cd frontend && npm run dev
```

## Common Tasks

### Running the Application
See [Quick Start Guide](./IMPLEMENTATION_QUICK_START.md)

### Adding a New API
1. Create service in `backend/services/`
2. Add cache implementation
3. Update controller to use service
4. Document in service README

### Modifying Cache TTLs
Edit `backend/.env`:
```bash
CACHE_GEOCODING_TTL=86400
CACHE_WEATHER_TTL=900
CACHE_SOLAR_DATA_TTL=2592000
CACHE_WIND_DATA_TTL=2592000
```

### Troubleshooting
See [Quick Start Guide - Troubleshooting](./IMPLEMENTATION_QUICK_START.md#troubleshooting)

## Contributing

When adding new documentation:

1. **Place it in the right location**:
   - General docs → `docs/`
   - Specs → `.kiro/specs/renewable-energy-estimator/`
   - Component docs → Next to the component (e.g., `backend/services/`)

2. **Update this README** with a link and description

3. **Update main README.md** if it's a major document

4. **Use clear formatting**:
   - Headers for sections
   - Code blocks for examples
   - Links to related docs

## Support

For questions or issues:
1. Check the relevant documentation file
2. Review the [Quick Start Guide](./IMPLEMENTATION_QUICK_START.md) troubleshooting section
3. Check the main [README.md](../README.md)
4. Review the [Requirements](../.kiro/specs/renewable-energy-estimator/requirements.md) and [Design](../.kiro/specs/renewable-energy-estimator/design.md) documents

## Version History

- **v1.0** (2026-03-30): Initial documentation structure
  - Quick Start Guide
  - Environment Setup
  - Architecture Changes
  - Caching Explained

---

Last Updated: 2026-03-30

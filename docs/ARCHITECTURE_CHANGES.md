# Architecture Changes and Decisions

This document tracks major architectural decisions and changes made during the implementation of Stratos Power.

## Major Simplifications

### 1. Removed Database Layer (Completed)

**Decision**: Remove PostgreSQL/SQLite database and all persistence features

**Rationale**:
- Simplifies deployment (no database setup required)
- Reduces infrastructure complexity
- Faster development and testing
- Sufficient for MVP use case

**Impact**:
- ❌ No saved locations feature
- ❌ No user accounts or authentication
- ❌ No location comparison feature
- ❌ No historical analysis tracking
- ✅ All calculations done in real-time
- ✅ In-memory caching for API responses
- ✅ Stateless backend (easier to scale)

**Files Removed**:
- `backend/database/` directory
- Location repository and service
- Database migrations
- SavedLocation persistence logic

---

### 2. API Selection Changes (Completed)

**Original Plan**:
- Solar: NASA POWER API (no key required)
- Wind: NASA POWER API (no key required)
- Weather: OpenWeatherMap
- Geocoding: Google Maps API

**Final Implementation**:
- ✅ Solar: **NREL Solar Resource API** (requires free API key)
- ✅ Wind: **NASA POWER API** (no key required)
- ✅ Weather: **OpenWeatherMap** (requires free API key)
- ✅ Geocoding: **Nominatim/OpenStreetMap** (no key required)

**Rationale for Changes**:

1. **NREL Solar API** (instead of NASA POWER):
   - More accurate US solar data
   - Simpler API response format
   - Better monthly breakdown
   - Free tier is generous (1,000 req/hour)
   - Trade-off: Requires API key signup

2. **Nominatim Geocoding** (instead of Google Maps):
   - Completely free, no API key needed
   - No billing or credit card required
   - Sufficient accuracy for location selection
   - OpenStreetMap data is comprehensive
   - Trade-off: 1 request/second limit (handled with caching)

**Benefits**:
- Reduced API key requirements (2 instead of 3)
- No Google Cloud Platform setup needed
- Lower barrier to entry for developers
- Still maintains high data quality

---

### 3. Caching Strategy (Implemented)

**Implementation**: In-memory caching with configurable TTLs

**Cache Configuration**:
```bash
CACHE_GEOCODING_TTL=86400        # 24 hours
CACHE_WEATHER_TTL=900            # 15 minutes
CACHE_SOLAR_DATA_TTL=2592000     # 30 days
CACHE_WIND_DATA_TTL=2592000      # 30 days
```

**Rationale**:
- Geocoding: Coordinates don't change, long TTL appropriate
- Weather: Real-time data, short TTL for freshness
- Solar/Wind: Historical data, very long TTL appropriate

**Implementation Details**:
- Thread-safe with sync.RWMutex
- Automatic cleanup when cache exceeds 1000 entries
- Cache keys rounded to 2 decimal places (~1km precision)
- No external dependencies (Redis, Memcached, etc.)

---

## Backend Architecture

### Final Structure

```
backend/
├── controllers/          # HTTP request handlers
│   ├── energy_controller.go
│   └── roi_controller.go
├── models/              # Data structures
│   ├── energy.go
│   ├── location.go
│   └── weather.go
├── routes/              # API route definitions
│   └── routes.go
├── services/            # Business logic & external APIs
│   ├── forecast_service.go
│   ├── geocoding_service.go
│   ├── recommendation_service.go
│   ├── roi_service.go
│   ├── solar_data_service.go
│   ├── solar_service.go
│   ├── validation.go
│   ├── weather_service.go
│   ├── wind_data_service.go
│   └── wind_service.go
└── .env                 # Configuration
```

### Service Layer Design

**External API Services** (fetch data from third parties):
- `geocoding_service.go` - Nominatim API integration
- `weather_service.go` - OpenWeatherMap API integration
- `solar_data_service.go` - NREL Solar API integration
- `wind_data_service.go` - NASA POWER API integration

**Calculation Services** (business logic):
- `solar_service.go` - Solar energy calculations and optimization
- `wind_service.go` - Wind energy calculations and optimization
- `forecast_service.go` - 12-month seasonal forecasting
- `roi_service.go` - Financial analysis and ROI calculations
- `recommendation_service.go` - System recommendations

**Utility Services**:
- `validation.go` - Input validation helpers

---

## Frontend Architecture

### Final Structure

```
frontend/
├── app/                 # Next.js App Router pages
│   ├── page.tsx        # Home page (location selection)
│   ├── results/        # Results page (energy estimates)
│   ├── forecast/       # Forecast visualization
│   └── analysis/       # Detailed analysis
├── components/          # React components
│   ├── ui/             # Base UI components
│   ├── LocationSelector.tsx
│   ├── InteractiveMap.tsx
│   ├── EnergyConfiguration.tsx
│   ├── VisualizationDashboard.tsx
│   ├── CalculationTransparency.tsx
│   ├── ROICalculator.tsx
│   ├── RecommendationCard.tsx
│   └── WeatherAdjustmentDisplay.tsx
├── lib/                 # Utilities
│   ├── api.ts          # Backend API client
│   ├── hooks.ts        # React Query hooks
│   └── query-client.ts # React Query configuration
└── types/               # TypeScript definitions
    └── energy.ts
```

### State Management

**React Query** for server state:
- Automatic caching and refetching
- Loading and error states
- Optimistic updates
- No Redux or complex state management needed

**React useState** for local UI state:
- Form inputs
- Map interactions
- UI toggles

---

## API Design

### Endpoints

```
GET  /health                    # Health check
GET  /api/energy                # Energy estimates
POST /api/roi                   # ROI calculation
```

### Removed Endpoints

These were planned but removed with database:
```
POST   /api/locations           # Save location
GET    /api/locations           # List locations
DELETE /api/locations/:id       # Delete location
GET    /api/locations/compare   # Compare locations
```

---

## Technology Stack

### Backend
- **Language**: Go 1.26+
- **Router**: Gorilla Mux
- **HTTP Client**: Standard library `net/http`
- **JSON**: Standard library `encoding/json`
- **Testing**: Standard library `testing`

### Frontend
- **Framework**: Next.js 16 (App Router)
- **Language**: TypeScript
- **Styling**: Tailwind CSS
- **State**: React Query
- **Maps**: Leaflet (OpenStreetMap)
- **Charts**: Recharts

### External Services
- **Solar Data**: NREL Solar Resource API
- **Wind Data**: NASA POWER API
- **Weather**: OpenWeatherMap API
- **Geocoding**: Nominatim/OpenStreetMap

---

## Performance Optimizations

### Implemented

1. **API Response Caching**:
   - In-memory cache with configurable TTLs
   - Reduces external API calls by 90%+
   - Thread-safe implementation

2. **Coordinate Rounding**:
   - Cache keys rounded to 2 decimal places
   - ~1km precision sufficient for energy estimates
   - Increases cache hit rate

3. **Retry Logic**:
   - Exponential backoff for failed API calls
   - 3 attempts with 1s, 2s, 4s delays
   - Prevents cascading failures

4. **Context Timeouts**:
   - 30-second timeout for energy calculations
   - 15-second timeout for external API calls
   - Prevents hanging requests

### Not Implemented (Future)

- Database query optimization (no database)
- CDN for static assets
- Server-side rendering optimization
- API rate limiting middleware
- Load balancing

---

## Security Considerations

### Implemented

1. **Environment Variables**:
   - API keys stored in `.env` files
   - Never committed to version control
   - `.env.example` templates provided

2. **CORS Configuration**:
   - Configured for localhost development
   - Should be restricted in production

3. **Input Validation**:
   - All user inputs validated
   - Coordinate ranges checked
   - Parameter bounds enforced

### Not Implemented (Future)

- Rate limiting per IP
- API key rotation
- Request signing
- User authentication (removed with database)
- SQL injection prevention (no database)

---

## Testing Strategy

### Implemented

- Unit tests for services
- Integration tests for external APIs
- Test coverage for calculation logic

### Not Implemented (Future)

- End-to-end tests (Playwright/Cypress)
- Property-based tests
- Load testing
- Performance benchmarks

---

## Deployment Considerations

### Current State

- Development-ready
- No database setup required
- Simple environment variable configuration
- Can run on single server

### Production Recommendations

1. **Environment**:
   - Use production API keys
   - Set appropriate cache TTLs
   - Configure CORS for production domain

2. **Scaling**:
   - Stateless backend (easy horizontal scaling)
   - In-memory cache per instance (consider Redis for multi-instance)
   - CDN for frontend static assets

3. **Monitoring**:
   - Log external API failures
   - Track cache hit rates
   - Monitor response times

---

## Future Enhancements

### Potential Additions

1. **Database Layer** (if needed):
   - Add PostgreSQL for saved locations
   - Implement user accounts
   - Enable location comparison

2. **Advanced Features**:
   - Historical weather data analysis
   - Machine learning for better predictions
   - Integration with more data sources

3. **Performance**:
   - Redis for distributed caching
   - GraphQL API
   - WebSocket for real-time updates

4. **User Experience**:
   - Mobile app (React Native)
   - Offline mode
   - Export reports to PDF

---

## Lessons Learned

1. **Simplicity Wins**: Removing the database made development and deployment much easier
2. **Free APIs**: Nominatim and NASA POWER provide excellent free alternatives
3. **Caching is Critical**: In-memory caching dramatically improves performance
4. **Type Safety**: TypeScript caught many bugs early in frontend development
5. **Testing**: Unit tests for calculation logic provided confidence in accuracy

---

## Version History

- **v1.0** (Current): MVP with real-time calculations, no persistence
- **v0.1** (Initial): Planned with database, more complex architecture

---

Last Updated: 2026-03-30

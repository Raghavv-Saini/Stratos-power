# Stratos Power Frontend

Next.js-based frontend for renewable energy estimation.

## Setup

### Environment Variables

1. Copy the example environment file:
   ```bash
   cp .env.example .env.local
   ```

2. Configure the following required variables in `.env.local`:

   **Backend API Configuration:**
   - `NEXT_PUBLIC_API_URL` - Backend API base URL (default: http://localhost:8080)

   **Google Maps API:**
   - `NEXT_PUBLIC_GOOGLE_MAPS_API_KEY` - Google Maps API key for geocoding and map display

### Getting API Keys

#### Google Maps API
1. Go to [Google Cloud Console](https://console.cloud.google.com/)
2. Create a new project or select an existing one
3. Enable the following APIs:
   - Geocoding API
   - Maps JavaScript API
4. Create credentials (API Key)
5. Copy the API key to `NEXT_PUBLIC_GOOGLE_MAPS_API_KEY`

**Note:** The same Google Maps API key should be used in both frontend and backend `.env` files.

### Installation

```bash
npm install
```

### Running the Development Server

```bash
npm run dev
```

The application will be available at `http://localhost:3000`.

### Building for Production

```bash
npm run build
npm start
```

## Features

- Location search and map-based selection
- Solar and wind energy estimation with configurable parameters
- Interactive energy visualization dashboard
- 12-month energy output forecasting
- ROI and financial analysis
- Equipment optimization recommendations
- Multi-location comparison
- Saved locations management

## Project Structure

```
frontend/
├── app/                 # Next.js App Router pages
├── components/          # React components
├── lib/                 # Utility functions and API clients
├── types/               # TypeScript type definitions
├── public/              # Static assets
├── .env.example         # Example environment variables
└── README.md           # This file
```

## Dependencies

- Next.js 14+
- React 18+
- TypeScript
- Tailwind CSS
- Chart.js or Recharts (for visualizations)
- React Query (for API state management)
- Leaflet or Google Maps JavaScript API (for map interaction)

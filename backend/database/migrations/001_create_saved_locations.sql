-- Migration: Create saved_locations table
-- Description: Stores user-saved locations with complete energy estimate data

CREATE TABLE IF NOT EXISTS saved_locations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    latitude DECIMAL(10, 8) NOT NULL,
    longitude DECIMAL(11, 8) NOT NULL,
    energy_data JSONB NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Index for coordinate-based queries
CREATE INDEX IF NOT EXISTS idx_saved_locations_coords ON saved_locations(latitude, longitude);

-- Index for sorting by creation date
CREATE INDEX IF NOT EXISTS idx_saved_locations_created ON saved_locations(created_at DESC);

-- Comments for documentation
COMMENT ON TABLE saved_locations IS 'Stores saved locations with complete energy estimate data';
COMMENT ON COLUMN saved_locations.id IS 'Unique identifier for the saved location';
COMMENT ON COLUMN saved_locations.name IS 'User-provided name for the location';
COMMENT ON COLUMN saved_locations.latitude IS 'Latitude coordinate (-90 to 90)';
COMMENT ON COLUMN saved_locations.longitude IS 'Longitude coordinate (-180 to 180)';
COMMENT ON COLUMN saved_locations.energy_data IS 'Complete EnergyEstimate object stored as JSONB';
COMMENT ON COLUMN saved_locations.created_at IS 'Timestamp when location was saved';
COMMENT ON COLUMN saved_locations.updated_at IS 'Timestamp when location was last updated';

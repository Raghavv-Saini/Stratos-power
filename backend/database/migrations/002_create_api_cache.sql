-- Migration: Create api_cache table (optional)
-- Description: Caches external API responses to minimize API calls and improve performance

CREATE TABLE IF NOT EXISTS api_cache (
    cache_key VARCHAR(255) PRIMARY KEY,
    cache_value JSONB NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Index for expiration-based cleanup queries
CREATE INDEX IF NOT EXISTS idx_api_cache_expires ON api_cache(expires_at);

-- Comments for documentation
COMMENT ON TABLE api_cache IS 'Caches external API responses with expiration times';
COMMENT ON COLUMN api_cache.cache_key IS 'Unique key identifying the cached data (e.g., "geocode:address" or "weather:lat,lng")';
COMMENT ON COLUMN api_cache.cache_value IS 'Cached API response stored as JSONB';
COMMENT ON COLUMN api_cache.expires_at IS 'Timestamp when cache entry expires';
COMMENT ON COLUMN api_cache.created_at IS 'Timestamp when cache entry was created';

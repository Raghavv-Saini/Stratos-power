package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"stratos-power-backend/backend/models"
)

// GeocodingService handles geocoding operations using Nominatim (OpenStreetMap)
type GeocodingService interface {
	Geocode(ctx context.Context, address string) (*models.Location, error)
	ReverseGeocode(ctx context.Context, coords models.Coordinates) (*models.Location, error)
}

type geocodingService struct {
	httpClient *http.Client
	cache      *geocodingCache
	baseURL    string
	userAgent  string
}

// geocodingCache provides in-memory caching for geocoding results
type geocodingCache struct {
	mu      sync.RWMutex
	entries map[string]*cacheEntry
	ttl     time.Duration
}

type cacheEntry struct {
	location  *models.Location
	expiresAt time.Time
}

// Nominatim API response structure
type nominatimResult struct {
	Lat         string `json:"lat"`
	Lon         string `json:"lon"`
	DisplayName string `json:"display_name"`
}

// NewGeocodingService creates a new geocoding service instance
func NewGeocodingService(cacheTTL time.Duration) GeocodingService {
	return &geocodingService{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		cache: &geocodingCache{
			entries: make(map[string]*cacheEntry),
			ttl:     cacheTTL,
		},
		baseURL:   "https://nominatim.openstreetmap.org",
		userAgent: "StratosPower/1.0",
	}
}

// NewGeocodingServiceWithClient creates a new geocoding service with custom HTTP client (for testing)
func NewGeocodingServiceWithClient(cacheTTL time.Duration, httpClient *http.Client, baseURL string) GeocodingService {
	return &geocodingService{
		httpClient: httpClient,
		cache: &geocodingCache{
			entries: make(map[string]*cacheEntry),
			ttl:     cacheTTL,
		},
		baseURL:   baseURL,
		userAgent: "StratosPower/1.0",
	}
}

// Geocode converts an address to coordinates (forward geocoding)
func (s *geocodingService) Geocode(ctx context.Context, address string) (*models.Location, error) {
	if address == "" {
		return nil, fmt.Errorf("address cannot be empty")
	}

	// Check cache first
	cacheKey := fmt.Sprintf("forward:%s", address)
	if cached := s.cache.get(cacheKey); cached != nil {
		return cached, nil
	}

	// Build API request URL
	params := url.Values{}
	params.Add("q", address)
	params.Add("format", "json")
	params.Add("limit", "1")

	requestURL := fmt.Sprintf("%s/search?%s", s.baseURL, params.Encode())

	// Make API request
	req, err := http.NewRequestWithContext(ctx, "GET", requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create geocoding request: %w", err)
	}

	// Set required User-Agent header (Nominatim ToS requirement)
	req.Header.Set("User-Agent", s.userAgent)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("geocoding API request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read geocoding response: %w", err)
	}

	// Parse response (Nominatim returns an array)
	var results []nominatimResult
	if err := json.Unmarshal(body, &results); err != nil {
		return nil, fmt.Errorf("failed to parse geocoding response: %w", err)
	}

	// Check if we have results
	if len(results) == 0 {
		return nil, fmt.Errorf("no results found for address: %s", address)
	}

	// Extract location from first result
	result := results[0]

	// Parse lat/lon strings to float64
	lat, err := strconv.ParseFloat(result.Lat, 64)
	if err != nil {
		return nil, fmt.Errorf("failed to parse latitude: %w", err)
	}

	lon, err := strconv.ParseFloat(result.Lon, 64)
	if err != nil {
		return nil, fmt.Errorf("failed to parse longitude: %w", err)
	}

	location := &models.Location{
		Coordinates: models.Coordinates{
			Latitude:  lat,
			Longitude: lon,
		},
		Name: result.DisplayName,
	}

	// Cache the result
	s.cache.set(cacheKey, location)

	return location, nil
}

// ReverseGeocode converts coordinates to an address (reverse geocoding)
func (s *geocodingService) ReverseGeocode(ctx context.Context, coords models.Coordinates) (*models.Location, error) {
	// Validate coordinates
	if coords.Latitude < -90 || coords.Latitude > 90 {
		return nil, fmt.Errorf("invalid latitude: must be between -90 and 90")
	}
	if coords.Longitude < -180 || coords.Longitude > 180 {
		return nil, fmt.Errorf("invalid longitude: must be between -180 and 180")
	}

	// Check cache first
	cacheKey := fmt.Sprintf("reverse:%.6f,%.6f", coords.Latitude, coords.Longitude)
	if cached := s.cache.get(cacheKey); cached != nil {
		return cached, nil
	}

	// Build API request URL
	params := url.Values{}
	params.Add("lat", fmt.Sprintf("%.6f", coords.Latitude))
	params.Add("lon", fmt.Sprintf("%.6f", coords.Longitude))
	params.Add("format", "json")

	requestURL := fmt.Sprintf("%s/reverse?%s", s.baseURL, params.Encode())

	// Make API request
	req, err := http.NewRequestWithContext(ctx, "GET", requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create reverse geocoding request: %w", err)
	}

	// Set required User-Agent header (Nominatim ToS requirement)
	req.Header.Set("User-Agent", s.userAgent)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("reverse geocoding API request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read reverse geocoding response: %w", err)
	}

	// Parse response (reverse geocoding returns a single object, not an array)
	var result nominatimResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse reverse geocoding response: %w", err)
	}

	// Check if we have a valid result
	if result.DisplayName == "" {
		// Return location with coordinates but no name
		location := &models.Location{
			Coordinates: coords,
			Name:        fmt.Sprintf("%.6f, %.6f", coords.Latitude, coords.Longitude),
		}
		return location, nil
	}

	// Create location with the display name
	location := &models.Location{
		Coordinates: coords,
		Name:        result.DisplayName,
	}

	// Cache the result
	s.cache.set(cacheKey, location)

	return location, nil
}

// Cache methods

func (c *geocodingCache) get(key string) *models.Location {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, exists := c.entries[key]
	if !exists {
		return nil
	}

	// Check if entry has expired
	if time.Now().After(entry.expiresAt) {
		return nil
	}

	return entry.location
}

func (c *geocodingCache) set(key string, location *models.Location) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.entries[key] = &cacheEntry{
		location:  location,
		expiresAt: time.Now().Add(c.ttl),
	}

	// Clean up expired entries periodically (simple approach)
	if len(c.entries) > 1000 {
		c.cleanupExpired()
	}
}

func (c *geocodingCache) cleanupExpired() {
	now := time.Now()
	for key, entry := range c.entries {
		if now.After(entry.expiresAt) {
			delete(c.entries, key)
		}
	}
}

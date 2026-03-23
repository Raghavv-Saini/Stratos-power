package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	"stratos-power-backend/internal/models"
)

// GeocodingService handles geocoding operations using Google Maps API
type GeocodingService interface {
	Geocode(ctx context.Context, address string) (*models.Location, error)
	ReverseGeocode(ctx context.Context, coords models.Coordinates) (*models.Location, error)
}

type geocodingService struct {
	apiKey     string
	httpClient *http.Client
	cache      *geocodingCache
	baseURL    string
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

// Google Maps Geocoding API response structures
type geocodingResponse struct {
	Results []geocodingResult `json:"results"`
	Status  string            `json:"status"`
	Error   string            `json:"error_message,omitempty"`
}

type geocodingResult struct {
	FormattedAddress string   `json:"formatted_address"`
	Geometry         geometry `json:"geometry"`
}

type geometry struct {
	Location latLng `json:"location"`
}

type latLng struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// NewGeocodingService creates a new geocoding service instance
func NewGeocodingService(apiKey string, cacheTTL time.Duration) GeocodingService {
	return &geocodingService{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		cache: &geocodingCache{
			entries: make(map[string]*cacheEntry),
			ttl:     cacheTTL,
		},
		baseURL: "https://maps.googleapis.com/maps/api/geocode/json",
	}
}

// NewGeocodingServiceWithClient creates a new geocoding service with custom HTTP client (for testing)
func NewGeocodingServiceWithClient(apiKey string, cacheTTL time.Duration, httpClient *http.Client, baseURL string) GeocodingService {
	return &geocodingService{
		apiKey:     apiKey,
		httpClient: httpClient,
		cache: &geocodingCache{
			entries: make(map[string]*cacheEntry),
			ttl:     cacheTTL,
		},
		baseURL: baseURL,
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
	params.Add("address", address)
	params.Add("key", s.apiKey)

	requestURL := fmt.Sprintf("%s?%s", s.baseURL, params.Encode())

	// Make API request
	req, err := http.NewRequestWithContext(ctx, "GET", requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create geocoding request: %w", err)
	}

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

	// Parse response
	var geoResp geocodingResponse
	if err := json.Unmarshal(body, &geoResp); err != nil {
		return nil, fmt.Errorf("failed to parse geocoding response: %w", err)
	}

	// Handle API errors
	if geoResp.Status != "OK" {
		return nil, s.handleGeocodingError(geoResp.Status, geoResp.Error)
	}

	// Check if we have results
	if len(geoResp.Results) == 0 {
		return nil, fmt.Errorf("no results found for address: %s", address)
	}

	// Extract location from first result
	result := geoResp.Results[0]
	location := &models.Location{
		Coordinates: models.Coordinates{
			Latitude:  result.Geometry.Location.Lat,
			Longitude: result.Geometry.Location.Lng,
		},
		Name: result.FormattedAddress,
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
	params.Add("latlng", fmt.Sprintf("%.6f,%.6f", coords.Latitude, coords.Longitude))
	params.Add("key", s.apiKey)

	requestURL := fmt.Sprintf("%s?%s", s.baseURL, params.Encode())

	// Make API request
	req, err := http.NewRequestWithContext(ctx, "GET", requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create reverse geocoding request: %w", err)
	}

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

	// Parse response
	var geoResp geocodingResponse
	if err := json.Unmarshal(body, &geoResp); err != nil {
		return nil, fmt.Errorf("failed to parse reverse geocoding response: %w", err)
	}

	// Handle API errors
	if geoResp.Status != "OK" {
		return nil, s.handleGeocodingError(geoResp.Status, geoResp.Error)
	}

	// Check if we have results
	if len(geoResp.Results) == 0 {
		// Return location with coordinates but no name
		location := &models.Location{
			Coordinates: coords,
			Name:        fmt.Sprintf("%.6f, %.6f", coords.Latitude, coords.Longitude),
		}
		return location, nil
	}

	// Extract location from first result
	result := geoResp.Results[0]
	location := &models.Location{
		Coordinates: coords,
		Name:        result.FormattedAddress,
	}

	// Cache the result
	s.cache.set(cacheKey, location)

	return location, nil
}

// handleGeocodingError converts Google Maps API error status to descriptive error
func (s *geocodingService) handleGeocodingError(status, errorMsg string) error {
	switch status {
	case "ZERO_RESULTS":
		return fmt.Errorf("no results found for the provided location")
	case "OVER_QUERY_LIMIT":
		return fmt.Errorf("geocoding API quota exceeded, please try again later")
	case "REQUEST_DENIED":
		return fmt.Errorf("geocoding request denied: invalid API key or permissions")
	case "INVALID_REQUEST":
		return fmt.Errorf("invalid geocoding request: missing or invalid parameters")
	case "UNKNOWN_ERROR":
		return fmt.Errorf("geocoding service temporarily unavailable, please try again")
	default:
		if errorMsg != "" {
			return fmt.Errorf("geocoding failed: %s", errorMsg)
		}
		return fmt.Errorf("geocoding failed with status: %s", status)
	}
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

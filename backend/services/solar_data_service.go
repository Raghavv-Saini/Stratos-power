package services

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"stratos-power-backend/backend/models"
)

// SolarDataService defines the interface for solar irradiance data operations
type SolarDataService interface {
	GetSolarIrradiance(ctx context.Context, coords models.Coordinates) (float64, error)
}

// solarDataService implements SolarDataService using NASA POWER API
type solarDataService struct {
	apiKey     string
	apiURL     string
	httpClient *http.Client
	cache      *solarDataCache
}

// solarDataCache provides in-memory caching for solar data
type solarDataCache struct {
	mu      sync.RWMutex
	entries map[string]*solarCacheEntry
	ttl     time.Duration
}

type solarCacheEntry struct {
	irradiance float64
	timestamp  time.Time
}

// nasaPowerResponse represents the API response from NASA POWER
type nasaPowerResponse struct {
	Properties struct {
		Parameter struct {
			AllSkyInsolation map[string]float64 `json:"ALLSKY_SFC_SW_DWN"` // All Sky Surface Shortwave Downward Irradiance
		} `json:"parameter"`
	} `json:"properties"`
	Messages []string `json:"messages,omitempty"`
}

// nrelResponse represents the API response from NREL Solar Resource Data
type nrelResponse struct {
	Outputs struct {
		AvgGHI json.RawMessage `json:"avg_ghi"` // Parse manually to handle different types
	} `json:"outputs"`
}

// nrelAvgGHI represents the avg_ghi object structure
type nrelAvgGHI struct {
	Annual  float64            `json:"annual"`
	Monthly map[string]float64 `json:"monthly"`
}

// openMeteoResponse represents the API response from Open-Meteo
type openMeteoResponse struct {
	Hourly struct {
		Time               []string  `json:"time"`
		ShortwaveRadiation []float64 `json:"shortwave_radiation"`
	} `json:"hourly"`
}

// NewSolarDataService creates a new solar data service instance
func NewSolarDataService() SolarDataService {
	apiKey := os.Getenv("SOLAR_DATA_API_KEY")
	apiURL := os.Getenv("SOLAR_DATA_API_URL")

	// Default to NREL API
	if apiURL == "" {
		apiURL = "https://developer.nrel.gov/api/solar/solar_resource/v1.json"
	}

	cacheTTL := 30 * 24 * time.Hour // Default 30 days
	if ttlStr := os.Getenv("CACHE_SOLAR_DATA_TTL"); ttlStr != "" {
		if seconds, err := time.ParseDuration(ttlStr + "s"); err == nil {
			cacheTTL = seconds
		}
	}

	return &solarDataService{
		apiKey: apiKey,
		apiURL: apiURL,
		httpClient: &http.Client{
			Timeout: 15 * time.Second, // Longer timeout for historical data
		},
		cache: &solarDataCache{
			entries: make(map[string]*solarCacheEntry),
			ttl:     cacheTTL,
		},
	}
}

// GetSolarIrradiance retrieves Peak Sun Hours (PSH) for the given coordinates
// Returns average annual solar irradiance in kWh/m²/day
func (s *solarDataService) GetSolarIrradiance(ctx context.Context, coords models.Coordinates) (float64, error) {
	// Validate coordinates
	if coords.Latitude < -90 || coords.Latitude > 90 {
		return 0, fmt.Errorf("invalid latitude: must be between -90 and 90")
	}
	if coords.Longitude < -180 || coords.Longitude > 180 {
		return 0, fmt.Errorf("invalid longitude: must be between -180 and 180")
	}

	// Check cache first
	if cached := s.cache.get(coords); cached > 0 {
		return cached, nil
	}

	// Fetch from API with retry logic
	irradiance, err := s.fetchWithRetry(ctx, coords, 3)
	if err != nil {
		return 0, err
	}

	// Cache the result
	s.cache.set(coords, irradiance)

	return irradiance, nil
}

// fetchWithRetry attempts to fetch solar data with exponential backoff retry logic
func (s *solarDataService) fetchWithRetry(ctx context.Context, coords models.Coordinates, maxRetries int) (float64, error) {
	var lastErr error

	for attempt := 0; attempt < maxRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff: 1s, 2s, 4s
			backoff := time.Duration(math.Pow(2, float64(attempt-1))) * time.Second
			select {
			case <-time.After(backoff):
			case <-ctx.Done():
				return 0, ctx.Err()
			}
		}

		irradiance, err := s.fetchSolarData(ctx, coords)
		if err == nil {
			return irradiance, nil
		}

		lastErr = err

		// Don't retry on validation errors
		if isValidationError(err) {
			return 0, err
		}
	}

	return 0, fmt.Errorf("failed to fetch solar data after %d attempts: %w", maxRetries, lastErr)
}

// fetchSolarData makes the actual API request to NREL or Open-Meteo
func (s *solarDataService) fetchSolarData(ctx context.Context, coords models.Coordinates) (float64, error) {
	// Check if using NREL, NASA POWER, or Open-Meteo based on URL
	if strings.Contains(s.apiURL, "nrel.gov") {
		return s.fetchNRELData(ctx, coords)
	} else if strings.Contains(s.apiURL, "open-meteo.com") {
		return s.fetchOpenMeteoData(ctx, coords)
	}
	return s.fetchNASAPowerData(ctx, coords)
}

// fetchNRELData fetches data from NREL Solar Resource API
func (s *solarDataService) fetchNRELData(ctx context.Context, coords models.Coordinates) (float64, error) {
	// NREL Solar Resource API v1
	// Returns annual average GHI (Global Horizontal Irradiance) in kWh/m²/day
	url := fmt.Sprintf("%s?api_key=%s&lat=%.6f&lon=%.6f",
		s.apiURL, s.apiKey, coords.Latitude, coords.Longitude)

	// Create HTTP request with context
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create NREL API request: %w", err)
	}

	// Add User-Agent header (required by NREL API)
	req.Header.Set("User-Agent", "StratosPower/1.0")

	// Execute request
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("NREL API request failed: %w", err)
	}
	defer resp.Body.Close()

	// Check HTTP status
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("NREL API returned status %d", resp.StatusCode)
	}

	// Parse response
	var apiResp nrelResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return 0, fmt.Errorf("failed to parse NREL API response: %w", err)
	}

	// Parse avg_ghi - it might be a string or an object
	var avgGHI nrelAvgGHI
	if err := json.Unmarshal(apiResp.Outputs.AvgGHI, &avgGHI); err != nil {
		// If it fails, try to parse as a string
		var strValue string
		if err2 := json.Unmarshal(apiResp.Outputs.AvgGHI, &strValue); err2 == nil {
			// It's a string, try to parse it as a float
			var parsed float64
			if _, err3 := fmt.Sscanf(strValue, "%f", &parsed); err3 == nil {
				avgGHI.Annual = parsed
			} else {
				return 0, fmt.Errorf("failed to parse avg_ghi string value: %s", strValue)
			}
		} else {
			return 0, fmt.Errorf("failed to parse avg_ghi: %w", err)
		}
	}

	avgIrradiance := avgGHI.Annual

	if avgIrradiance <= 0 {
		return 0, fmt.Errorf("no valid solar irradiance data for location")
	}

	// Validate result is reasonable (0-12 kWh/m²/day)
	if avgIrradiance < 0 || avgIrradiance > 12 {
		return 0, fmt.Errorf("invalid solar irradiance value: %.2f kWh/m²/day", avgIrradiance)
	}

	return avgIrradiance, nil
}

// fetchOpenMeteoData fetches data from Open-Meteo API (free, no API key needed)
func (s *solarDataService) fetchOpenMeteoData(ctx context.Context, coords models.Coordinates) (float64, error) {
	// Open-Meteo Forecast API - get current solar radiation and 7-day history
	// Returns shortwave radiation in W/m²
	url := fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%.6f&longitude=%.6f&current=shortwave_radiation&hourly=shortwave_radiation&past_days=7",
		coords.Latitude, coords.Longitude)

	// Create HTTP request with context
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create Open-Meteo API request: %w", err)
	}

	// Add User-Agent header
	req.Header.Set("User-Agent", "StratosPower/1.0")

	// Execute request
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("Open-Meteo API request failed: %w", err)
	}
	defer resp.Body.Close()

	// Check HTTP status
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("Open-Meteo API returned status %d", resp.StatusCode)
	}

	// Parse response
	var apiResp openMeteoResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return 0, fmt.Errorf("failed to parse Open-Meteo API response: %w", err)
	}

	// Calculate average daily irradiance from hourly data (last 7 days)
	// Convert W/m² to kWh/m²/day
	if len(apiResp.Hourly.ShortwaveRadiation) == 0 {
		return 0, fmt.Errorf("no solar radiation data available for location")
	}

	// Sum all hourly values and convert to daily average
	var totalRadiation float64
	var validHours int
	for _, radiation := range apiResp.Hourly.ShortwaveRadiation {
		if radiation >= 0 { // Filter out invalid values
			totalRadiation += radiation
			validHours++
		}
	}

	if validHours == 0 {
		return 0, fmt.Errorf("no valid solar radiation data for location")
	}

	// Average hourly radiation in W/m²
	avgHourlyRadiation := totalRadiation / float64(validHours)

	// Convert to kWh/m²/day
	// Average over 24 hours, accounting for nighttime (no radiation)
	// Typical daylight is ~12 hours, so multiply by 12 and divide by 1000
	avgDailyIrradiance := (avgHourlyRadiation * 12) / 1000

	// Validate result is reasonable (0-12 kWh/m²/day)
	if avgDailyIrradiance < 0 || avgDailyIrradiance > 12 {
		return 0, fmt.Errorf("invalid solar irradiance value: %.2f kWh/m²/day", avgDailyIrradiance)
	}

	return avgDailyIrradiance, nil
}

// fetchNASAPowerData makes the actual API request to NASA POWER
func (s *solarDataService) fetchNASAPowerData(ctx context.Context, coords models.Coordinates) (float64, error) {
	// NASA POWER API parameters:
	// - parameters: ALLSKY_SFC_SW_DWN (All Sky Surface Shortwave Downward Irradiance)
	// - community: RE (Renewable Energy)
	// - temporal-api: monthly (monthly averages)
	// - start/end: last complete year for historical data
	currentYear := time.Now().Year()
	dataYear := currentYear - 1 // Use previous year for complete data

	url := fmt.Sprintf("%s?parameters=ALLSKY_SFC_SW_DWN&community=RE&longitude=%.6f&latitude=%.6f&start=%d&end=%d&format=JSON",
		s.apiURL, coords.Longitude, coords.Latitude, dataYear, dataYear)

	// Create HTTP request with context
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create solar data API request: %w", err)
	}

	// Add API key header if available (for NREL API)
	if s.apiKey != "" {
		req.Header.Set("X-Api-Key", s.apiKey)
	}

	// Execute request
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("solar data API request failed: %w", err)
	}
	defer resp.Body.Close()

	// Check HTTP status
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("solar data API returned status %d", resp.StatusCode)
	}

	// Parse response
	var apiResp nasaPowerResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return 0, fmt.Errorf("failed to parse solar data API response: %w", err)
	}

	// Extract monthly irradiance values
	monthlyValues := apiResp.Properties.Parameter.AllSkyInsolation
	if len(monthlyValues) == 0 {
		return 0, fmt.Errorf("no solar irradiance data available for location")
	}

	// Calculate annual average from monthly values
	// NASA POWER returns values in kWh/m²/day
	var sum float64
	var count int
	for _, value := range monthlyValues {
		if value >= 0 { // Filter out invalid values (usually -999)
			sum += value
			count++
		}
	}

	if count == 0 {
		return 0, fmt.Errorf("no valid solar irradiance data for location")
	}

	avgIrradiance := sum / float64(count)

	// Validate result is reasonable (0-12 kWh/m²/day)
	if avgIrradiance < 0 || avgIrradiance > 12 {
		return 0, fmt.Errorf("invalid solar irradiance value: %.2f kWh/m²/day", avgIrradiance)
	}

	return avgIrradiance, nil
}

// isValidationError checks if an error is a validation error that shouldn't be retried
func isValidationError(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return strings.Contains(errStr, "invalid latitude") ||
		strings.Contains(errStr, "invalid longitude") ||
		strings.Contains(errStr, "invalid solar irradiance value")
}

// Cache methods

func (c *solarDataCache) get(coords models.Coordinates) float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()

	key := solarCacheKey(coords)
	entry, exists := c.entries[key]
	if !exists {
		return 0
	}

	// Check if entry is expired
	if time.Since(entry.timestamp) > c.ttl {
		return 0
	}

	return entry.irradiance
}

func (c *solarDataCache) set(coords models.Coordinates, irradiance float64) {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := solarCacheKey(coords)
	c.entries[key] = &solarCacheEntry{
		irradiance: irradiance,
		timestamp:  time.Now(),
	}

	// Clean up expired entries periodically (simple cleanup on write)
	if len(c.entries) > 1000 {
		c.cleanupExpired()
	}
}

func (c *solarDataCache) cleanupExpired() {
	now := time.Now()
	for key, entry := range c.entries {
		if now.Sub(entry.timestamp) > c.ttl {
			delete(c.entries, key)
		}
	}
}

func solarCacheKey(coords models.Coordinates) string {
	// Round to 2 decimal places (~1km precision) for cache key
	// Solar data doesn't vary significantly at finer resolutions
	return fmt.Sprintf("%.2f,%.2f", coords.Latitude, coords.Longitude)
}

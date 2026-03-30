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

// WeibullParams represents Weibull distribution parameters for wind speed modeling
type WeibullParams struct {
	K float64 // Shape parameter (typically 1.5-3.0)
	C float64 // Scale parameter (related to mean wind speed)
}

// WindDataService defines the interface for wind speed data operations
type WindDataService interface {
	GetWindSpeed(ctx context.Context, coords models.Coordinates) (float64, error)
	GetWeibullParameters(ctx context.Context, coords models.Coordinates) (*WeibullParams, error)
}

// windDataService implements WindDataService using NASA POWER API
type windDataService struct {
	apiKey     string
	apiURL     string
	httpClient *http.Client
	cache      *windDataCache
}

// windDataCache provides in-memory caching for wind data
type windDataCache struct {
	mu      sync.RWMutex
	entries map[string]*windCacheEntry
	ttl     time.Duration
}

type windCacheEntry struct {
	windSpeed     float64
	weibullParams *WeibullParams
	timestamp     time.Time
	hasWeibull    bool
}

// nasaPowerWindResponse represents the API response from NASA POWER for wind data
type nasaPowerWindResponse struct {
	Properties struct {
		Parameter struct {
			WindSpeed10m map[string]float64 `json:"WS10M"` // Wind Speed at 10 Meters
			WindSpeed50m map[string]float64 `json:"WS50M"` // Wind Speed at 50 Meters (if available)
		} `json:"parameter"`
	} `json:"properties"`
	Messages []string `json:"messages,omitempty"`
}

// openMeteoWindResponse represents the API response from Open-Meteo for wind data
type openMeteoWindResponse struct {
	Current struct {
		WindSpeed10m  float64 `json:"wind_speed_10m"`  // Current wind speed at 10m
		WindSpeed80m  float64 `json:"wind_speed_80m"`  // Current wind speed at 80m
		WindSpeed120m float64 `json:"wind_speed_120m"` // Current wind speed at 120m
	} `json:"current"`
	Hourly struct {
		Time          []string  `json:"time"`
		WindSpeed10m  []float64 `json:"wind_speed_10m"`
		WindSpeed80m  []float64 `json:"wind_speed_80m"`
		WindSpeed120m []float64 `json:"wind_speed_120m"`
	} `json:"hourly"`
}

// NewWindDataService creates a new wind data service instance
func NewWindDataService() WindDataService {
	apiKey := os.Getenv("WIND_DATA_API_KEY")
	apiURL := os.Getenv("WIND_DATA_API_URL")

	// Default to Open-Meteo API (no API key required)
	if apiURL == "" {
		apiURL = "https://api.open-meteo.com/v1/forecast"
	}

	cacheTTL := 30 * 24 * time.Hour // Default 30 days
	if ttlStr := os.Getenv("CACHE_WIND_DATA_TTL"); ttlStr != "" {
		if seconds, err := time.ParseDuration(ttlStr + "s"); err == nil {
			cacheTTL = seconds
		}
	}

	return &windDataService{
		apiKey: apiKey,
		apiURL: apiURL,
		httpClient: &http.Client{
			Timeout: 15 * time.Second, // Longer timeout for historical data
		},
		cache: &windDataCache{
			entries: make(map[string]*windCacheEntry),
			ttl:     cacheTTL,
		},
	}
}

// GetWindSpeed retrieves average wind speed for the given coordinates
// Returns average annual wind speed in m/s at 10m reference height
func (w *windDataService) GetWindSpeed(ctx context.Context, coords models.Coordinates) (float64, error) {
	// Validate coordinates
	if coords.Latitude < -90 || coords.Latitude > 90 {
		return 0, fmt.Errorf("invalid latitude: must be between -90 and 90")
	}
	if coords.Longitude < -180 || coords.Longitude > 180 {
		return 0, fmt.Errorf("invalid longitude: must be between -180 and 180")
	}

	// Check cache first
	if cached := w.cache.getWindSpeed(coords); cached > 0 {
		return cached, nil
	}

	// Fetch from API with retry logic
	windSpeed, weibullParams, err := w.fetchWithRetry(ctx, coords, 3)
	if err != nil {
		return 0, err
	}

	// Cache the result
	w.cache.set(coords, windSpeed, weibullParams)

	return windSpeed, nil
}

// GetWeibullParameters retrieves Weibull distribution parameters for wind speed modeling
// Returns nil if Weibull parameters are not available from the data source
func (w *windDataService) GetWeibullParameters(ctx context.Context, coords models.Coordinates) (*WeibullParams, error) {
	// Validate coordinates
	if coords.Latitude < -90 || coords.Latitude > 90 {
		return nil, fmt.Errorf("invalid latitude: must be between -90 and 90")
	}
	if coords.Longitude < -180 || coords.Longitude > 180 {
		return nil, fmt.Errorf("invalid longitude: must be between -180 and 180")
	}

	// Check cache first
	if cached := w.cache.getWeibullParams(coords); cached != nil {
		return cached, nil
	}

	// Fetch from API with retry logic
	_, weibullParams, err := w.fetchWithRetry(ctx, coords, 3)
	if err != nil {
		return nil, err
	}

	// Cache the result
	w.cache.set(coords, 0, weibullParams) // Wind speed already cached from previous call

	return weibullParams, nil
}

// fetchWithRetry attempts to fetch wind data with exponential backoff retry logic
func (w *windDataService) fetchWithRetry(ctx context.Context, coords models.Coordinates, maxRetries int) (float64, *WeibullParams, error) {
	var lastErr error

	for attempt := 0; attempt < maxRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff: 1s, 2s, 4s
			backoff := time.Duration(math.Pow(2, float64(attempt-1))) * time.Second
			select {
			case <-time.After(backoff):
			case <-ctx.Done():
				return 0, nil, ctx.Err()
			}
		}

		windSpeed, weibullParams, err := w.fetchWindData(ctx, coords)
		if err == nil {
			return windSpeed, weibullParams, nil
		}

		lastErr = err

		// Don't retry on validation errors
		if isWindValidationError(err) {
			return 0, nil, err
		}
	}

	return 0, nil, fmt.Errorf("failed to fetch wind data after %d attempts: %w", maxRetries, lastErr)
}

// fetchWindData makes the actual API request to NASA POWER or Open-Meteo
func (w *windDataService) fetchWindData(ctx context.Context, coords models.Coordinates) (float64, *WeibullParams, error) {
	// Check if using Open-Meteo or NASA POWER based on URL
	if strings.Contains(w.apiURL, "open-meteo.com") {
		return w.fetchOpenMeteoWindData(ctx, coords)
	}
	return w.fetchNASAPowerWindData(ctx, coords)
}

// fetchOpenMeteoWindData fetches current and historical wind data from Open-Meteo
func (w *windDataService) fetchOpenMeteoWindData(ctx context.Context, coords models.Coordinates) (float64, *WeibullParams, error) {
	// Open-Meteo Forecast API - get current wind speed and 7-day history for Weibull calculation
	// Request wind speed at multiple heights (10m, 80m, 120m)
	url := fmt.Sprintf("%s?latitude=%.6f&longitude=%.6f&current=wind_speed_10m,wind_speed_80m,wind_speed_120m&hourly=wind_speed_10m,wind_speed_80m,wind_speed_120m&past_days=7",
		w.apiURL, coords.Latitude, coords.Longitude)

	// Create HTTP request with context
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create Open-Meteo API request: %w", err)
	}

	// Add User-Agent header
	req.Header.Set("User-Agent", "StratosPower/1.0")

	// Execute request
	resp, err := w.httpClient.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("Open-Meteo API request failed: %w", err)
	}
	defer resp.Body.Close()

	// Check HTTP status
	if resp.StatusCode != http.StatusOK {
		return 0, nil, fmt.Errorf("Open-Meteo API returned status %d", resp.StatusCode)
	}

	// Parse response
	var apiResp openMeteoWindResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return 0, nil, fmt.Errorf("failed to parse Open-Meteo API response: %w", err)
	}

	// Use current wind speed at 10m as baseline
	currentWindSpeed := apiResp.Current.WindSpeed10m
	if currentWindSpeed < 0 {
		return 0, nil, fmt.Errorf("no valid wind speed data for location")
	}

	// Calculate average wind speed from hourly data for Weibull parameters
	var sum float64
	var count int
	for _, speed := range apiResp.Hourly.WindSpeed10m {
		if speed >= 0 {
			sum += speed
			count++
		}
	}

	if count == 0 {
		return 0, nil, fmt.Errorf("no valid historical wind speed data for location")
	}

	avgWindSpeed := sum / float64(count)

	// Calculate Weibull parameters from historical data
	// Using method of moments estimation
	// k (shape) typically ranges from 1.5 to 3.0 for wind
	// c (scale) is related to mean wind speed: mean ≈ c * Γ(1 + 1/k)

	// Calculate variance
	var variance float64
	for _, speed := range apiResp.Hourly.WindSpeed10m {
		if speed >= 0 {
			diff := speed - avgWindSpeed
			variance += diff * diff
		}
	}
	variance /= float64(count)
	stdDev := math.Sqrt(variance)

	// Estimate Weibull k parameter from coefficient of variation
	cv := stdDev / avgWindSpeed
	k := math.Pow(cv, -1.086) // Empirical approximation

	// Clamp k to reasonable range
	if k < 1.5 {
		k = 1.5
	} else if k > 3.0 {
		k = 3.0
	}

	// Calculate c parameter from mean and k
	// mean = c * Γ(1 + 1/k)
	// Γ(1 + 1/k) ≈ 0.9 for k=2 (typical value)
	gamma := 0.886 + 0.114*k // Approximation for Γ(1 + 1/k)
	c := avgWindSpeed / gamma

	weibullParams := &WeibullParams{
		K: k,
		C: c,
	}

	// Validate result is reasonable (0-50 m/s)
	if currentWindSpeed < 0 || currentWindSpeed > 50 {
		return 0, nil, fmt.Errorf("invalid wind speed value: %.2f m/s", currentWindSpeed)
	}

	return currentWindSpeed, weibullParams, nil
}

// fetchNASAPowerWindData makes the actual API request to NASA POWER
func (w *windDataService) fetchNASAPowerWindData(ctx context.Context, coords models.Coordinates) (float64, *WeibullParams, error) {
	// NASA POWER API parameters:
	// - parameters: WS10M (Wind Speed at 10 Meters), WS50M (Wind Speed at 50 Meters)
	// - community: RE (Renewable Energy)
	// - temporal-api: monthly (monthly averages)
	// - start/end: last complete year for historical data
	currentYear := time.Now().Year()
	dataYear := currentYear - 1 // Use previous year for complete data

	url := fmt.Sprintf("%s?parameters=WS10M,WS50M&community=RE&longitude=%.6f&latitude=%.6f&start=%d&end=%d&format=JSON",
		w.apiURL, coords.Longitude, coords.Latitude, dataYear, dataYear)

	// Create HTTP request with context
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create wind data API request: %w", err)
	}

	// Add API key header if available (for NREL API)
	if w.apiKey != "" {
		req.Header.Set("X-Api-Key", w.apiKey)
	}

	// Execute request
	resp, err := w.httpClient.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("wind data API request failed: %w", err)
	}
	defer resp.Body.Close()

	// Check HTTP status
	if resp.StatusCode != http.StatusOK {
		return 0, nil, fmt.Errorf("wind data API returned status %d", resp.StatusCode)
	}

	// Parse response
	var apiResp nasaPowerWindResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return 0, nil, fmt.Errorf("failed to parse wind data API response: %w", err)
	}

	// Extract monthly wind speed values at 10m
	monthlyValues := apiResp.Properties.Parameter.WindSpeed10m
	if len(monthlyValues) == 0 {
		return 0, nil, fmt.Errorf("no wind speed data available for location")
	}

	// Calculate annual average from monthly values
	// NASA POWER returns values in m/s
	var sum float64
	var count int
	for _, value := range monthlyValues {
		if value >= 0 { // Filter out invalid values (usually -999)
			sum += value
			count++
		}
	}

	if count == 0 {
		return 0, nil, fmt.Errorf("no valid wind speed data for location")
	}

	avgWindSpeed := sum / float64(count)

	// Validate result is reasonable (0-50 m/s for average wind speed)
	if avgWindSpeed < 0 || avgWindSpeed > 50 {
		return 0, nil, fmt.Errorf("invalid wind speed value: %.2f m/s", avgWindSpeed)
	}

	// Attempt to derive Weibull parameters from monthly data
	// Note: NASA POWER doesn't provide Weibull parameters directly
	// We estimate them from the monthly wind speed data
	weibullParams := estimateWeibullParams(monthlyValues)

	return avgWindSpeed, weibullParams, nil
}

// estimateWeibullParams estimates Weibull distribution parameters from monthly wind speed data
// This is a simplified estimation; more accurate methods would use hourly data
func estimateWeibullParams(monthlyValues map[string]float64) *WeibullParams {
	// Collect valid values
	var values []float64
	for _, value := range monthlyValues {
		if value >= 0 {
			values = append(values, value)
		}
	}

	if len(values) < 3 {
		return nil // Not enough data for estimation
	}

	// Calculate mean and standard deviation
	var sum, sumSq float64
	for _, v := range values {
		sum += v
		sumSq += v * v
	}
	mean := sum / float64(len(values))
	variance := (sumSq / float64(len(values))) - (mean * mean)
	stdDev := math.Sqrt(variance)

	if mean <= 0 || stdDev <= 0 {
		return nil
	}

	// Estimate Weibull parameters using method of moments
	// k (shape) approximation: k ≈ (σ/μ)^(-1.086)
	// c (scale) approximation: c ≈ μ / Γ(1 + 1/k)
	cv := stdDev / mean // Coefficient of variation

	if cv <= 0 {
		return nil
	}

	// Simplified k estimation
	k := math.Pow(cv, -1.086)

	// Clamp k to reasonable range (1.5-3.0)
	if k < 1.5 {
		k = 1.5
	} else if k > 3.0 {
		k = 3.0
	}

	// Simplified c estimation using approximation
	// Γ(1 + 1/k) ≈ 1 for k around 2
	gamma := 0.5 * (math.Sqrt(math.Pi) / k) * (1 + 0.25/k)
	c := mean / gamma

	// Validate c is reasonable
	if c <= 0 || c > 100 {
		return nil
	}

	return &WeibullParams{
		K: k,
		C: c,
	}
}

// isWindValidationError checks if an error is a validation error that shouldn't be retried
func isWindValidationError(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return strings.Contains(errStr, "invalid latitude") ||
		strings.Contains(errStr, "invalid longitude") ||
		strings.Contains(errStr, "invalid wind speed value")
}

// Cache methods

func (c *windDataCache) getWindSpeed(coords models.Coordinates) float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()

	key := windCacheKey(coords)
	entry, exists := c.entries[key]
	if !exists {
		return 0
	}

	// Check if entry is expired
	if time.Since(entry.timestamp) > c.ttl {
		return 0
	}

	return entry.windSpeed
}

func (c *windDataCache) getWeibullParams(coords models.Coordinates) *WeibullParams {
	c.mu.RLock()
	defer c.mu.RUnlock()

	key := windCacheKey(coords)
	entry, exists := c.entries[key]
	if !exists {
		return nil
	}

	// Check if entry is expired
	if time.Since(entry.timestamp) > c.ttl {
		return nil
	}

	if !entry.hasWeibull {
		return nil
	}

	return entry.weibullParams
}

func (c *windDataCache) set(coords models.Coordinates, windSpeed float64, weibullParams *WeibullParams) {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := windCacheKey(coords)

	// Check if entry already exists
	existingEntry, exists := c.entries[key]

	if exists {
		// Update existing entry
		if windSpeed > 0 {
			existingEntry.windSpeed = windSpeed
		}
		if weibullParams != nil {
			existingEntry.weibullParams = weibullParams
			existingEntry.hasWeibull = true
		}
		existingEntry.timestamp = time.Now()
	} else {
		// Create new entry
		c.entries[key] = &windCacheEntry{
			windSpeed:     windSpeed,
			weibullParams: weibullParams,
			timestamp:     time.Now(),
			hasWeibull:    weibullParams != nil,
		}
	}

	// Clean up expired entries periodically (simple cleanup on write)
	if len(c.entries) > 1000 {
		c.cleanupExpired()
	}
}

func (c *windDataCache) cleanupExpired() {
	now := time.Now()
	for key, entry := range c.entries {
		if now.Sub(entry.timestamp) > c.ttl {
			delete(c.entries, key)
		}
	}
}

func windCacheKey(coords models.Coordinates) string {
	// Round to 2 decimal places (~1km precision) for cache key
	// Wind data doesn't vary significantly at finer resolutions
	return fmt.Sprintf("%.2f,%.2f", coords.Latitude, coords.Longitude)
}

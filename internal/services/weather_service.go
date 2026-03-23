package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"

	"stratos-power-backend/internal/models"
)

// WeatherService defines the interface for weather data operations
type WeatherService interface {
	GetCurrentWeather(ctx context.Context, coords models.Coordinates) (*models.WeatherData, error)
	GetCloudCover(ctx context.Context, coords models.Coordinates) (float64, error)
	GetRealTimeWindSpeed(ctx context.Context, coords models.Coordinates) (float64, error)
}

// weatherService implements WeatherService using OpenWeatherMap API
type weatherService struct {
	apiKey     string
	apiURL     string
	httpClient *http.Client
	cache      *weatherCache
}

// weatherCache provides in-memory caching for weather data
type weatherCache struct {
	mu      sync.RWMutex
	entries map[string]*weatherCacheEntry
	ttl     time.Duration
}

type weatherCacheEntry struct {
	data      *models.WeatherData
	timestamp time.Time
}

// openWeatherMapResponse represents the API response from OpenWeatherMap
type openWeatherMapResponse struct {
	Clouds struct {
		All float64 `json:"all"` // Cloud cover percentage
	} `json:"clouds"`
	Wind struct {
		Speed float64 `json:"speed"` // Wind speed in m/s
	} `json:"wind"`
	Main struct {
		Temp float64 `json:"temp"` // Temperature in Celsius
	} `json:"main"`
	Cod     interface{} `json:"cod"`     // Can be int or string
	Message string      `json:"message"` // Error message if any
}

// NewWeatherService creates a new weather service instance
func NewWeatherService() WeatherService {
	apiKey := os.Getenv("WEATHER_API_KEY")
	apiURL := os.Getenv("WEATHER_API_URL")

	if apiURL == "" {
		apiURL = "https://api.openweathermap.org/data/2.5"
	}

	cacheTTL := 15 * time.Minute // Default 15 minutes
	if ttlStr := os.Getenv("CACHE_WEATHER_TTL"); ttlStr != "" {
		if seconds, err := time.ParseDuration(ttlStr + "s"); err == nil {
			cacheTTL = seconds
		}
	}

	return &weatherService{
		apiKey: apiKey,
		apiURL: apiURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		cache: &weatherCache{
			entries: make(map[string]*weatherCacheEntry),
			ttl:     cacheTTL,
		},
	}
}

// GetCurrentWeather retrieves current weather data for the given coordinates
func (s *weatherService) GetCurrentWeather(ctx context.Context, coords models.Coordinates) (*models.WeatherData, error) {
	// Check cache first
	if cached := s.cache.get(coords); cached != nil {
		return cached, nil
	}

	// Validate API key
	if s.apiKey == "" {
		return nil, fmt.Errorf("weather API key not configured")
	}

	// Build API request URL
	url := fmt.Sprintf("%s/weather?lat=%.6f&lon=%.6f&appid=%s&units=metric",
		s.apiURL, coords.Latitude, coords.Longitude, s.apiKey)

	// Create HTTP request with context
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create weather API request: %w", err)
	}

	// Execute request
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("weather API request failed: %w", err)
	}
	defer resp.Body.Close()

	// Check HTTP status
	if resp.StatusCode != http.StatusOK {
		var apiResp openWeatherMapResponse
		if err := json.NewDecoder(resp.Body).Decode(&apiResp); err == nil && apiResp.Message != "" {
			return nil, fmt.Errorf("weather API error (status %d): %s", resp.StatusCode, apiResp.Message)
		}
		return nil, fmt.Errorf("weather API returned status %d", resp.StatusCode)
	}

	// Parse response
	var apiResp openWeatherMapResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse weather API response: %w", err)
	}

	// Convert to internal model
	weatherData := &models.WeatherData{
		CloudCover:       apiResp.Clouds.All,
		CurrentWindSpeed: apiResp.Wind.Speed,
		Temperature:      apiResp.Main.Temp,
	}

	// Cache the result
	s.cache.set(coords, weatherData)

	return weatherData, nil
}

// GetCloudCover retrieves only the cloud cover percentage
func (s *weatherService) GetCloudCover(ctx context.Context, coords models.Coordinates) (float64, error) {
	weather, err := s.GetCurrentWeather(ctx, coords)
	if err != nil {
		return 0, fmt.Errorf("failed to get cloud cover: %w", err)
	}
	return weather.CloudCover, nil
}

// GetRealTimeWindSpeed retrieves only the current wind speed
func (s *weatherService) GetRealTimeWindSpeed(ctx context.Context, coords models.Coordinates) (float64, error) {
	weather, err := s.GetCurrentWeather(ctx, coords)
	if err != nil {
		return 0, fmt.Errorf("failed to get wind speed: %w", err)
	}
	return weather.CurrentWindSpeed, nil
}

// Cache methods

func (c *weatherCache) get(coords models.Coordinates) *models.WeatherData {
	c.mu.RLock()
	defer c.mu.RUnlock()

	key := cacheKey(coords)
	entry, exists := c.entries[key]
	if !exists {
		return nil
	}

	// Check if entry is expired
	if time.Since(entry.timestamp) > c.ttl {
		return nil
	}

	return entry.data
}

func (c *weatherCache) set(coords models.Coordinates, data *models.WeatherData) {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := cacheKey(coords)
	c.entries[key] = &weatherCacheEntry{
		data:      data,
		timestamp: time.Now(),
	}

	// Clean up expired entries (simple cleanup on write)
	c.cleanupExpired()
}

func (c *weatherCache) cleanupExpired() {
	now := time.Now()
	for key, entry := range c.entries {
		if now.Sub(entry.timestamp) > c.ttl {
			delete(c.entries, key)
		}
	}
}

func cacheKey(coords models.Coordinates) string {
	// Round to 4 decimal places (~11m precision) for cache key
	return fmt.Sprintf("%.4f,%.4f", coords.Latitude, coords.Longitude)
}

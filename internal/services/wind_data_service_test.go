package services

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"stratos-power-backend/internal/models"
)

func TestNewWindDataService(t *testing.T) {
	// Test with default configuration
	service := NewWindDataService()
	if service == nil {
		t.Fatal("Expected non-nil service")
	}

	// Test with custom API URL
	os.Setenv("WIND_DATA_API_URL", "https://custom-api.example.com")
	defer os.Unsetenv("WIND_DATA_API_URL")

	service = NewWindDataService()
	if service == nil {
		t.Fatal("Expected non-nil service with custom URL")
	}
}

func TestGetWindSpeed_ValidCoordinates(t *testing.T) {
	// Create mock server
	mockResponse := nasaPowerWindResponse{
		Properties: struct {
			Parameter struct {
				WindSpeed10m map[string]float64 `json:"WS10M"`
				WindSpeed50m map[string]float64 `json:"WS50M"`
			} `json:"parameter"`
		}{
			Parameter: struct {
				WindSpeed10m map[string]float64 `json:"WS10M"`
				WindSpeed50m map[string]float64 `json:"WS50M"`
			}{
				WindSpeed10m: map[string]float64{
					"202301": 6.5,
					"202302": 7.0,
					"202303": 6.8,
					"202304": 6.2,
					"202305": 5.9,
					"202306": 5.5,
					"202307": 5.3,
					"202308": 5.6,
					"202309": 6.0,
					"202310": 6.4,
					"202311": 6.7,
					"202312": 6.9,
				},
			},
		},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(mockResponse)
	}))
	defer server.Close()

	// Create service with mock server URL
	service := &windDataService{
		apiURL: server.URL,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
		cache: &windDataCache{
			entries: make(map[string]*windCacheEntry),
			ttl:     30 * 24 * time.Hour,
		},
	}

	coords := models.Coordinates{
		Latitude:  37.7749,
		Longitude: -122.4194,
	}

	windSpeed, err := service.GetWindSpeed(context.Background(), coords)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Expected average: (6.5+7.0+6.8+6.2+5.9+5.5+5.3+5.6+6.0+6.4+6.7+6.9)/12 = 6.233
	expectedAvg := 6.233
	if windSpeed < expectedAvg-0.1 || windSpeed > expectedAvg+0.1 {
		t.Errorf("Expected wind speed around %.2f m/s, got %.2f m/s", expectedAvg, windSpeed)
	}
}

func TestGetWindSpeed_InvalidLatitude(t *testing.T) {
	service := NewWindDataService()

	coords := models.Coordinates{
		Latitude:  91.0, // Invalid
		Longitude: -122.4194,
	}

	_, err := service.GetWindSpeed(context.Background(), coords)
	if err == nil {
		t.Fatal("Expected error for invalid latitude")
	}

	if !isWindValidationError(err) {
		t.Errorf("Expected validation error, got: %v", err)
	}
}

func TestGetWindSpeed_InvalidLongitude(t *testing.T) {
	service := NewWindDataService()

	coords := models.Coordinates{
		Latitude:  37.7749,
		Longitude: -181.0, // Invalid
	}

	_, err := service.GetWindSpeed(context.Background(), coords)
	if err == nil {
		t.Fatal("Expected error for invalid longitude")
	}

	if !isWindValidationError(err) {
		t.Errorf("Expected validation error, got: %v", err)
	}
}

func TestGetWindSpeed_Caching(t *testing.T) {
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		mockResponse := nasaPowerWindResponse{
			Properties: struct {
				Parameter struct {
					WindSpeed10m map[string]float64 `json:"WS10M"`
					WindSpeed50m map[string]float64 `json:"WS50M"`
				} `json:"parameter"`
			}{
				Parameter: struct {
					WindSpeed10m map[string]float64 `json:"WS10M"`
					WindSpeed50m map[string]float64 `json:"WS50M"`
				}{
					WindSpeed10m: map[string]float64{
						"202301": 6.5,
						"202302": 7.0,
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(mockResponse)
	}))
	defer server.Close()

	service := &windDataService{
		apiURL: server.URL,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
		cache: &windDataCache{
			entries: make(map[string]*windCacheEntry),
			ttl:     30 * 24 * time.Hour,
		},
	}

	coords := models.Coordinates{
		Latitude:  37.7749,
		Longitude: -122.4194,
	}

	// First call - should hit API
	_, err := service.GetWindSpeed(context.Background(), coords)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if callCount != 1 {
		t.Errorf("Expected 1 API call, got %d", callCount)
	}

	// Second call - should use cache
	_, err = service.GetWindSpeed(context.Background(), coords)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if callCount != 1 {
		t.Errorf("Expected 1 API call (cached), got %d", callCount)
	}
}

func TestGetWindSpeed_NoData(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mockResponse := nasaPowerWindResponse{
			Properties: struct {
				Parameter struct {
					WindSpeed10m map[string]float64 `json:"WS10M"`
					WindSpeed50m map[string]float64 `json:"WS50M"`
				} `json:"parameter"`
			}{
				Parameter: struct {
					WindSpeed10m map[string]float64 `json:"WS10M"`
					WindSpeed50m map[string]float64 `json:"WS50M"`
				}{
					WindSpeed10m: map[string]float64{},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(mockResponse)
	}))
	defer server.Close()

	service := &windDataService{
		apiURL: server.URL,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
		cache: &windDataCache{
			entries: make(map[string]*windCacheEntry),
			ttl:     30 * 24 * time.Hour,
		},
	}

	coords := models.Coordinates{
		Latitude:  37.7749,
		Longitude: -122.4194,
	}

	_, err := service.GetWindSpeed(context.Background(), coords)
	if err == nil {
		t.Fatal("Expected error for no data")
	}
}

func TestGetWindSpeed_InvalidValues(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mockResponse := nasaPowerWindResponse{
			Properties: struct {
				Parameter struct {
					WindSpeed10m map[string]float64 `json:"WS10M"`
					WindSpeed50m map[string]float64 `json:"WS50M"`
				} `json:"parameter"`
			}{
				Parameter: struct {
					WindSpeed10m map[string]float64 `json:"WS10M"`
					WindSpeed50m map[string]float64 `json:"WS50M"`
				}{
					WindSpeed10m: map[string]float64{
						"202301": -999, // Invalid value
						"202302": -999,
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(mockResponse)
	}))
	defer server.Close()

	service := &windDataService{
		apiURL: server.URL,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
		cache: &windDataCache{
			entries: make(map[string]*windCacheEntry),
			ttl:     30 * 24 * time.Hour,
		},
	}

	coords := models.Coordinates{
		Latitude:  37.7749,
		Longitude: -122.4194,
	}

	_, err := service.GetWindSpeed(context.Background(), coords)
	if err == nil {
		t.Fatal("Expected error for invalid values")
	}
}

func TestGetWindSpeed_APIFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	service := &windDataService{
		apiURL: server.URL,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
		cache: &windDataCache{
			entries: make(map[string]*windCacheEntry),
			ttl:     30 * 24 * time.Hour,
		},
	}

	coords := models.Coordinates{
		Latitude:  37.7749,
		Longitude: -122.4194,
	}

	_, err := service.GetWindSpeed(context.Background(), coords)
	if err == nil {
		t.Fatal("Expected error for API failure")
	}
}

func TestGetWeibullParameters_ValidData(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mockResponse := nasaPowerWindResponse{
			Properties: struct {
				Parameter struct {
					WindSpeed10m map[string]float64 `json:"WS10M"`
					WindSpeed50m map[string]float64 `json:"WS50M"`
				} `json:"parameter"`
			}{
				Parameter: struct {
					WindSpeed10m map[string]float64 `json:"WS10M"`
					WindSpeed50m map[string]float64 `json:"WS50M"`
				}{
					WindSpeed10m: map[string]float64{
						"202301": 6.5,
						"202302": 7.0,
						"202303": 6.8,
						"202304": 6.2,
						"202305": 5.9,
						"202306": 5.5,
						"202307": 5.3,
						"202308": 5.6,
						"202309": 6.0,
						"202310": 6.4,
						"202311": 6.7,
						"202312": 6.9,
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(mockResponse)
	}))
	defer server.Close()

	service := &windDataService{
		apiURL: server.URL,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
		cache: &windDataCache{
			entries: make(map[string]*windCacheEntry),
			ttl:     30 * 24 * time.Hour,
		},
	}

	coords := models.Coordinates{
		Latitude:  37.7749,
		Longitude: -122.4194,
	}

	params, err := service.GetWeibullParameters(context.Background(), coords)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if params == nil {
		t.Fatal("Expected non-nil Weibull parameters")
	}

	// Check that k is in reasonable range (1.5-3.0)
	if params.K < 1.5 || params.K > 3.0 {
		t.Errorf("Expected k in range [1.5, 3.0], got %.2f", params.K)
	}

	// Check that c is positive and reasonable
	if params.C <= 0 || params.C > 100 {
		t.Errorf("Expected c in range (0, 100], got %.2f", params.C)
	}
}

func TestGetWeibullParameters_InvalidCoordinates(t *testing.T) {
	service := NewWindDataService()

	coords := models.Coordinates{
		Latitude:  91.0, // Invalid
		Longitude: -122.4194,
	}

	_, err := service.GetWeibullParameters(context.Background(), coords)
	if err == nil {
		t.Fatal("Expected error for invalid latitude")
	}
}

func TestEstimateWeibullParams(t *testing.T) {
	tests := []struct {
		name          string
		monthlyValues map[string]float64
		expectNil     bool
	}{
		{
			name: "Valid data",
			monthlyValues: map[string]float64{
				"202301": 6.5,
				"202302": 7.0,
				"202303": 6.8,
				"202304": 6.2,
			},
			expectNil: false,
		},
		{
			name: "Insufficient data",
			monthlyValues: map[string]float64{
				"202301": 6.5,
				"202302": 7.0,
			},
			expectNil: true,
		},
		{
			name: "Invalid values",
			monthlyValues: map[string]float64{
				"202301": -999,
				"202302": -999,
				"202303": -999,
			},
			expectNil: true,
		},
		{
			name:          "Empty data",
			monthlyValues: map[string]float64{},
			expectNil:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := estimateWeibullParams(tt.monthlyValues)
			if tt.expectNil && params != nil {
				t.Errorf("Expected nil params, got %+v", params)
			}
			if !tt.expectNil && params == nil {
				t.Error("Expected non-nil params, got nil")
			}
			if params != nil {
				if params.K < 1.5 || params.K > 3.0 {
					t.Errorf("Expected k in range [1.5, 3.0], got %.2f", params.K)
				}
				if params.C <= 0 {
					t.Errorf("Expected positive c, got %.2f", params.C)
				}
			}
		})
	}
}

func TestWindCacheKey(t *testing.T) {
	coords1 := models.Coordinates{Latitude: 37.7749, Longitude: -122.4194}
	coords2 := models.Coordinates{Latitude: 37.7749, Longitude: -122.4194}
	coords3 := models.Coordinates{Latitude: 37.8000, Longitude: -122.5000}

	key1 := windCacheKey(coords1)
	key2 := windCacheKey(coords2)
	key3 := windCacheKey(coords3)

	if key1 != key2 {
		t.Error("Expected same cache key for identical coordinates")
	}

	if key1 == key3 {
		t.Error("Expected different cache key for different coordinates")
	}
}

func TestWindDataCache_Expiration(t *testing.T) {
	cache := &windDataCache{
		entries: make(map[string]*windCacheEntry),
		ttl:     100 * time.Millisecond, // Short TTL for testing
	}

	coords := models.Coordinates{
		Latitude:  37.7749,
		Longitude: -122.4194,
	}

	// Set cache entry
	cache.set(coords, 6.5, nil)

	// Should retrieve immediately
	windSpeed := cache.getWindSpeed(coords)
	if windSpeed != 6.5 {
		t.Errorf("Expected wind speed 6.5, got %.2f", windSpeed)
	}

	// Wait for expiration
	time.Sleep(150 * time.Millisecond)

	// Should return 0 after expiration
	windSpeed = cache.getWindSpeed(coords)
	if windSpeed != 0 {
		t.Errorf("Expected wind speed 0 after expiration, got %.2f", windSpeed)
	}
}

func TestIsWindValidationError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name:     "Nil error",
			err:      nil,
			expected: false,
		},
		{
			name:     "Invalid latitude",
			err:      &validationError{message: "invalid latitude: must be between -90 and 90"},
			expected: true,
		},
		{
			name:     "Invalid longitude",
			err:      &validationError{message: "invalid longitude: must be between -180 and 180"},
			expected: true,
		},
		{
			name:     "Invalid wind speed",
			err:      &validationError{message: "invalid wind speed value: 100.00 m/s"},
			expected: true,
		},
		{
			name:     "API error",
			err:      &validationError{message: "wind data API request failed"},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isWindValidationError(tt.err)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v for error: %v", tt.expected, result, tt.err)
			}
		})
	}
}

// validationError is a helper type for testing
type validationError struct {
	message string
}

func (e *validationError) Error() string {
	return e.message
}

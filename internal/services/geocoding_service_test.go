package services

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"stratos-power-backend/internal/models"
)

func TestGeocode(t *testing.T) {
	tests := []struct {
		name           string
		address        string
		mockResponse   geocodingResponse
		mockStatusCode int
		wantErr        bool
		errContains    string
		validateResult func(*testing.T, *models.Location)
	}{
		{
			name:    "successful forward geocoding",
			address: "1600 Amphitheatre Parkway, Mountain View, CA",
			mockResponse: geocodingResponse{
				Status: "OK",
				Results: []geocodingResult{
					{
						FormattedAddress: "1600 Amphitheatre Pkwy, Mountain View, CA 94043, USA",
						Geometry: geometry{
							Location: latLng{
								Lat: 37.4224764,
								Lng: -122.0842499,
							},
						},
					},
				},
			},
			mockStatusCode: http.StatusOK,
			wantErr:        false,
			validateResult: func(t *testing.T, loc *models.Location) {
				if loc.Latitude != 37.4224764 {
					t.Errorf("expected latitude 37.4224764, got %f", loc.Latitude)
				}
				if loc.Longitude != -122.0842499 {
					t.Errorf("expected longitude -122.0842499, got %f", loc.Longitude)
				}
				if loc.Name != "1600 Amphitheatre Pkwy, Mountain View, CA 94043, USA" {
					t.Errorf("unexpected name: %s", loc.Name)
				}
			},
		},
		{
			name:        "empty address",
			address:     "",
			wantErr:     true,
			errContains: "address cannot be empty",
		},
		{
			name:    "zero results",
			address: "nonexistent place xyz123",
			mockResponse: geocodingResponse{
				Status:  "ZERO_RESULTS",
				Results: []geocodingResult{},
			},
			mockStatusCode: http.StatusOK,
			wantErr:        true,
			errContains:    "no results found",
		},
		{
			name:    "API quota exceeded",
			address: "some address",
			mockResponse: geocodingResponse{
				Status: "OVER_QUERY_LIMIT",
			},
			mockStatusCode: http.StatusOK,
			wantErr:        true,
			errContains:    "quota exceeded",
		},
		{
			name:    "invalid API key",
			address: "some address",
			mockResponse: geocodingResponse{
				Status: "REQUEST_DENIED",
				Error:  "The provided API key is invalid",
			},
			mockStatusCode: http.StatusOK,
			wantErr:        true,
			errContains:    "denied",
		},
		{
			name:    "invalid request",
			address: "some address",
			mockResponse: geocodingResponse{
				Status: "INVALID_REQUEST",
			},
			mockStatusCode: http.StatusOK,
			wantErr:        true,
			errContains:    "invalid geocoding request",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Skip mock server for empty address test
			if tt.address == "" {
				service := NewGeocodingService("test-api-key", 24*time.Hour)
				ctx := context.Background()
				_, err := service.Geocode(ctx, tt.address)
				if (err != nil) != tt.wantErr {
					t.Errorf("Geocode() error = %v, wantErr %v", err, tt.wantErr)
				}
				if err != nil && tt.errContains != "" {
					if !contains(err.Error(), tt.errContains) {
						t.Errorf("error message %q does not contain %q", err.Error(), tt.errContains)
					}
				}
				return
			}

			// Create mock server
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.mockStatusCode)
				json.NewEncoder(w).Encode(tt.mockResponse)
			}))
			defer server.Close()

			// Create service with mock server
			httpClient := &http.Client{Timeout: 10 * time.Second}
			service := NewGeocodingServiceWithClient("test-api-key", 24*time.Hour, httpClient, server.URL)

			ctx := context.Background()
			result, err := service.Geocode(ctx, tt.address)

			if (err != nil) != tt.wantErr {
				t.Errorf("Geocode() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if err != nil && tt.errContains != "" {
				if !contains(err.Error(), tt.errContains) {
					t.Errorf("error message %q does not contain %q", err.Error(), tt.errContains)
				}
			}

			if !tt.wantErr && tt.validateResult != nil {
				tt.validateResult(t, result)
			}
		})
	}
}

func TestReverseGeocode(t *testing.T) {
	tests := []struct {
		name           string
		coords         models.Coordinates
		mockResponse   geocodingResponse
		mockStatusCode int
		wantErr        bool
		errContains    string
		validateResult func(*testing.T, *models.Location)
	}{
		{
			name: "successful reverse geocoding",
			coords: models.Coordinates{
				Latitude:  37.4224764,
				Longitude: -122.0842499,
			},
			mockResponse: geocodingResponse{
				Status: "OK",
				Results: []geocodingResult{
					{
						FormattedAddress: "1600 Amphitheatre Pkwy, Mountain View, CA 94043, USA",
						Geometry: geometry{
							Location: latLng{
								Lat: 37.4224764,
								Lng: -122.0842499,
							},
						},
					},
				},
			},
			mockStatusCode: http.StatusOK,
			wantErr:        false,
			validateResult: func(t *testing.T, loc *models.Location) {
				if loc.Name != "1600 Amphitheatre Pkwy, Mountain View, CA 94043, USA" {
					t.Errorf("unexpected name: %s", loc.Name)
				}
			},
		},
		{
			name: "invalid latitude - too high",
			coords: models.Coordinates{
				Latitude:  91.0,
				Longitude: 0.0,
			},
			wantErr:     true,
			errContains: "invalid latitude",
		},
		{
			name: "invalid latitude - too low",
			coords: models.Coordinates{
				Latitude:  -91.0,
				Longitude: 0.0,
			},
			wantErr:     true,
			errContains: "invalid latitude",
		},
		{
			name: "invalid longitude - too high",
			coords: models.Coordinates{
				Latitude:  0.0,
				Longitude: 181.0,
			},
			wantErr:     true,
			errContains: "invalid longitude",
		},
		{
			name: "invalid longitude - too low",
			coords: models.Coordinates{
				Latitude:  0.0,
				Longitude: -181.0,
			},
			wantErr:     true,
			errContains: "invalid longitude",
		},
		{
			name: "no results - returns coordinates as name",
			coords: models.Coordinates{
				Latitude:  0.0,
				Longitude: 0.0,
			},
			mockResponse: geocodingResponse{
				Status:  "OK",
				Results: []geocodingResult{},
			},
			mockStatusCode: http.StatusOK,
			wantErr:        false,
			validateResult: func(t *testing.T, loc *models.Location) {
				if loc.Name != "0.000000, 0.000000" {
					t.Errorf("expected coordinates as name, got: %s", loc.Name)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Skip mock server for validation tests
			if tt.coords.Latitude < -90 || tt.coords.Latitude > 90 ||
				tt.coords.Longitude < -180 || tt.coords.Longitude > 180 {
				service := NewGeocodingService("test-api-key", 24*time.Hour)
				ctx := context.Background()
				_, err := service.ReverseGeocode(ctx, tt.coords)
				if (err != nil) != tt.wantErr {
					t.Errorf("ReverseGeocode() error = %v, wantErr %v", err, tt.wantErr)
				}
				if err != nil && tt.errContains != "" {
					if !contains(err.Error(), tt.errContains) {
						t.Errorf("error message %q does not contain %q", err.Error(), tt.errContains)
					}
				}
				return
			}

			// Create mock server
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.mockStatusCode)
				json.NewEncoder(w).Encode(tt.mockResponse)
			}))
			defer server.Close()

			// Create service with mock server
			httpClient := &http.Client{Timeout: 10 * time.Second}
			service := NewGeocodingServiceWithClient("test-api-key", 24*time.Hour, httpClient, server.URL)

			ctx := context.Background()
			result, err := service.ReverseGeocode(ctx, tt.coords)

			if (err != nil) != tt.wantErr {
				t.Errorf("ReverseGeocode() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if err != nil && tt.errContains != "" {
				if !contains(err.Error(), tt.errContains) {
					t.Errorf("error message %q does not contain %q", err.Error(), tt.errContains)
				}
			}

			if !tt.wantErr && tt.validateResult != nil {
				tt.validateResult(t, result)
			}
		})
	}
}

func TestGeocodingCache(t *testing.T) {
	cache := &geocodingCache{
		entries: make(map[string]*cacheEntry),
		ttl:     100 * time.Millisecond,
	}

	location := &models.Location{
		Coordinates: models.Coordinates{
			Latitude:  37.4224764,
			Longitude: -122.0842499,
		},
		Name: "Test Location",
	}

	// Test cache set and get
	key := "test-key"
	cache.set(key, location)

	cached := cache.get(key)
	if cached == nil {
		t.Fatal("expected cached location, got nil")
	}

	if cached.Name != location.Name {
		t.Errorf("cached location name mismatch: got %s, want %s", cached.Name, location.Name)
	}

	// Test cache expiration
	time.Sleep(150 * time.Millisecond)
	expired := cache.get(key)
	if expired != nil {
		t.Error("expected nil for expired cache entry")
	}

	// Test cache miss
	missing := cache.get("nonexistent-key")
	if missing != nil {
		t.Error("expected nil for missing cache key")
	}
}

func TestGeocodingCacheCleanup(t *testing.T) {
	cache := &geocodingCache{
		entries: make(map[string]*cacheEntry),
		ttl:     50 * time.Millisecond,
	}

	location := &models.Location{
		Coordinates: models.Coordinates{Latitude: 0, Longitude: 0},
		Name:        "Test",
	}

	// Add multiple entries
	for i := 0; i < 10; i++ {
		cache.set(string(rune(i)), location)
	}

	if len(cache.entries) != 10 {
		t.Errorf("expected 10 cache entries, got %d", len(cache.entries))
	}

	// Wait for expiration
	time.Sleep(100 * time.Millisecond)

	// Trigger cleanup
	cache.cleanupExpired()

	if len(cache.entries) != 0 {
		t.Errorf("expected 0 cache entries after cleanup, got %d", len(cache.entries))
	}
}

func TestHandleGeocodingError(t *testing.T) {
	service := &geocodingService{}

	tests := []struct {
		status      string
		errorMsg    string
		wantContain string
	}{
		{"ZERO_RESULTS", "", "no results found"},
		{"OVER_QUERY_LIMIT", "", "quota exceeded"},
		{"REQUEST_DENIED", "", "denied"},
		{"INVALID_REQUEST", "", "invalid geocoding request"},
		{"UNKNOWN_ERROR", "", "temporarily unavailable"},
		{"CUSTOM_ERROR", "Custom error message", "Custom error message"},
		{"UNKNOWN_STATUS", "", "UNKNOWN_STATUS"},
	}

	for _, tt := range tests {
		t.Run(tt.status, func(t *testing.T) {
			err := service.handleGeocodingError(tt.status, tt.errorMsg)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !contains(err.Error(), tt.wantContain) {
				t.Errorf("error %q does not contain %q", err.Error(), tt.wantContain)
			}
		})
	}
}

func TestGeocodeWithCaching(t *testing.T) {
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		response := geocodingResponse{
			Status: "OK",
			Results: []geocodingResult{
				{
					FormattedAddress: "Test Address",
					Geometry: geometry{
						Location: latLng{Lat: 37.0, Lng: -122.0},
					},
				},
			},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	httpClient := &http.Client{Timeout: 10 * time.Second}
	service := NewGeocodingServiceWithClient("test-api-key", 1*time.Hour, httpClient, server.URL)

	ctx := context.Background()

	// First call - should hit the API
	_, err := service.Geocode(ctx, "test address")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 1 {
		t.Errorf("expected 1 API call, got %d", callCount)
	}

	// Second call with same address - should use cache
	_, err = service.Geocode(ctx, "test address")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 1 {
		t.Errorf("expected 1 API call (cached), got %d", callCount)
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && stringContains(s, substr)))
}

func stringContains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

package services

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"stratos-power-backend/backend/models"
)

func TestGeocode(t *testing.T) {
	tests := []struct {
		name           string
		address        string
		mockResponse   interface{}
		mockStatusCode int
		wantErr        bool
		errContains    string
		validateResult func(*testing.T, *models.Location)
	}{
		{
			name:    "successful forward geocoding",
			address: "1600 Amphitheatre Parkway, Mountain View, CA",
			mockResponse: []nominatimResult{
				{
					Lat:         "37.4224764",
					Lon:         "-122.0842499",
					DisplayName: "1600 Amphitheatre Pkwy, Mountain View, CA 94043, USA",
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
			name:           "zero results - empty array",
			address:        "nonexistent place xyz123",
			mockResponse:   []nominatimResult{},
			mockStatusCode: http.StatusOK,
			wantErr:        true,
			errContains:    "no results found",
		},
		{
			name:    "invalid latitude format",
			address: "some address",
			mockResponse: []nominatimResult{
				{
					Lat:         "invalid",
					Lon:         "-122.0",
					DisplayName: "Test",
				},
			},
			mockStatusCode: http.StatusOK,
			wantErr:        true,
			errContains:    "failed to parse latitude",
		},
		{
			name:    "invalid longitude format",
			address: "some address",
			mockResponse: []nominatimResult{
				{
					Lat:         "37.0",
					Lon:         "invalid",
					DisplayName: "Test",
				},
			},
			mockStatusCode: http.StatusOK,
			wantErr:        true,
			errContains:    "failed to parse longitude",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Skip mock server for empty address test
			if tt.address == "" {
				service := NewGeocodingService(24 * time.Hour)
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
				// Verify User-Agent header is set
				userAgent := r.Header.Get("User-Agent")
				if userAgent != "StratosPower/1.0" {
					t.Errorf("expected User-Agent 'StratosPower/1.0', got '%s'", userAgent)
				}

				w.WriteHeader(tt.mockStatusCode)
				json.NewEncoder(w).Encode(tt.mockResponse)
			}))
			defer server.Close()

			// Create service with mock server
			httpClient := &http.Client{Timeout: 10 * time.Second}
			service := NewGeocodingServiceWithClient(24*time.Hour, httpClient, server.URL)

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
		mockResponse   nominatimResult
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
			mockResponse: nominatimResult{
				Lat:         "37.4224764",
				Lon:         "-122.0842499",
				DisplayName: "1600 Amphitheatre Pkwy, Mountain View, CA 94043, USA",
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
			mockResponse: nominatimResult{
				Lat:         "",
				Lon:         "",
				DisplayName: "",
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
				service := NewGeocodingService(24 * time.Hour)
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
				// Verify User-Agent header is set
				userAgent := r.Header.Get("User-Agent")
				if userAgent != "StratosPower/1.0" {
					t.Errorf("expected User-Agent 'StratosPower/1.0', got '%s'", userAgent)
				}

				w.WriteHeader(tt.mockStatusCode)
				json.NewEncoder(w).Encode(tt.mockResponse)
			}))
			defer server.Close()

			// Create service with mock server
			httpClient := &http.Client{Timeout: 10 * time.Second}
			service := NewGeocodingServiceWithClient(24*time.Hour, httpClient, server.URL)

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

func TestGeocodeWithCaching(t *testing.T) {
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		response := []nominatimResult{
			{
				Lat:         "37.0",
				Lon:         "-122.0",
				DisplayName: "Test Address",
			},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	httpClient := &http.Client{Timeout: 10 * time.Second}
	service := NewGeocodingServiceWithClient(1*time.Hour, httpClient, server.URL)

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

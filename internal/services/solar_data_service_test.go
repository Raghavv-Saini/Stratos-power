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

func TestGetSolarIrradiance(t *testing.T) {
	tests := []struct {
		name           string
		coords         models.Coordinates
		mockResponse   nasaPowerResponse
		mockStatusCode int
		wantErr        bool
		wantMin        float64
		wantMax        float64
	}{
		{
			name: "valid coordinates - sunny location",
			coords: models.Coordinates{
				Latitude:  34.05,
				Longitude: -118.25,
			},
			mockResponse: nasaPowerResponse{
				Properties: struct {
					Parameter struct {
						AllSkyInsolation map[string]float64 `json:"ALLSKY_SFC_SW_DWN"`
					} `json:"parameter"`
				}{
					Parameter: struct {
						AllSkyInsolation map[string]float64 `json:"ALLSKY_SFC_SW_DWN"`
					}{
						AllSkyInsolation: map[string]float64{
							"01": 4.5, "02": 5.2, "03": 6.1, "04": 7.0,
							"05": 7.8, "06": 8.2, "07": 8.0, "08": 7.5,
							"09": 6.8, "10": 5.9, "11": 4.8, "12": 4.3,
						},
					},
				},
			},
			mockStatusCode: http.StatusOK,
			wantErr:        false,
			wantMin:        6.0,
			wantMax:        7.0,
		},
		{
			name: "valid coordinates - moderate location",
			coords: models.Coordinates{
				Latitude:  51.5,
				Longitude: -0.1,
			},
			mockResponse: nasaPowerResponse{
				Properties: struct {
					Parameter struct {
						AllSkyInsolation map[string]float64 `json:"ALLSKY_SFC_SW_DWN"`
					} `json:"parameter"`
				}{
					Parameter: struct {
						AllSkyInsolation map[string]float64 `json:"ALLSKY_SFC_SW_DWN"`
					}{
						AllSkyInsolation: map[string]float64{
							"01": 1.2, "02": 2.0, "03": 3.5, "04": 4.8,
							"05": 5.9, "06": 6.2, "07": 6.0, "08": 5.1,
							"09": 3.8, "10": 2.5, "11": 1.5, "12": 1.0,
						},
					},
				},
			},
			mockStatusCode: http.StatusOK,
			wantErr:        false,
			wantMin:        3.5,
			wantMax:        4.0,
		},
		{
			name: "invalid latitude - too high",
			coords: models.Coordinates{
				Latitude:  91.0,
				Longitude: 0.0,
			},
			wantErr: true,
		},
		{
			name: "invalid latitude - too low",
			coords: models.Coordinates{
				Latitude:  -91.0,
				Longitude: 0.0,
			},
			wantErr: true,
		},
		{
			name: "invalid longitude - too high",
			coords: models.Coordinates{
				Latitude:  0.0,
				Longitude: 181.0,
			},
			wantErr: true,
		},
		{
			name: "invalid longitude - too low",
			coords: models.Coordinates{
				Latitude:  0.0,
				Longitude: -181.0,
			},
			wantErr: true,
		},
		{
			name: "API returns error status",
			coords: models.Coordinates{
				Latitude:  0.0,
				Longitude: 0.0,
			},
			mockStatusCode: http.StatusInternalServerError,
			wantErr:        true,
		},
		{
			name: "no data available",
			coords: models.Coordinates{
				Latitude:  0.0,
				Longitude: 0.0,
			},
			mockResponse: nasaPowerResponse{
				Properties: struct {
					Parameter struct {
						AllSkyInsolation map[string]float64 `json:"ALLSKY_SFC_SW_DWN"`
					} `json:"parameter"`
				}{
					Parameter: struct {
						AllSkyInsolation map[string]float64 `json:"ALLSKY_SFC_SW_DWN"`
					}{
						AllSkyInsolation: map[string]float64{},
					},
				},
			},
			mockStatusCode: http.StatusOK,
			wantErr:        true,
		},
		{
			name: "all invalid values",
			coords: models.Coordinates{
				Latitude:  0.0,
				Longitude: 0.0,
			},
			mockResponse: nasaPowerResponse{
				Properties: struct {
					Parameter struct {
						AllSkyInsolation map[string]float64 `json:"ALLSKY_SFC_SW_DWN"`
					} `json:"parameter"`
				}{
					Parameter: struct {
						AllSkyInsolation map[string]float64 `json:"ALLSKY_SFC_SW_DWN"`
					}{
						AllSkyInsolation: map[string]float64{
							"01": -999, "02": -999, "03": -999, "04": -999,
							"05": -999, "06": -999, "07": -999, "08": -999,
							"09": -999, "10": -999, "11": -999, "12": -999,
						},
					},
				},
			},
			mockStatusCode: http.StatusOK,
			wantErr:        true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create mock server
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.mockStatusCode)
				if tt.mockStatusCode == http.StatusOK {
					json.NewEncoder(w).Encode(tt.mockResponse)
				}
			}))
			defer server.Close()

			// Create service with mock server
			service := &solarDataService{
				apiURL: server.URL,
				httpClient: &http.Client{
					Timeout: 5 * time.Second,
				},
				cache: &solarDataCache{
					entries: make(map[string]*solarCacheEntry),
					ttl:     30 * 24 * time.Hour,
				},
			}

			// Test GetSolarIrradiance
			ctx := context.Background()
			irradiance, err := service.GetSolarIrradiance(ctx, tt.coords)

			if tt.wantErr {
				if err == nil {
					t.Errorf("GetSolarIrradiance() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("GetSolarIrradiance() unexpected error: %v", err)
				return
			}

			if irradiance < tt.wantMin || irradiance > tt.wantMax {
				t.Errorf("GetSolarIrradiance() = %.2f, want between %.2f and %.2f", irradiance, tt.wantMin, tt.wantMax)
			}
		})
	}
}

func TestSolarDataCache(t *testing.T) {
	coords := models.Coordinates{
		Latitude:  37.7749,
		Longitude: -122.4194,
	}

	// Create mock server that tracks request count
	requestCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		w.WriteHeader(http.StatusOK)
		response := nasaPowerResponse{
			Properties: struct {
				Parameter struct {
					AllSkyInsolation map[string]float64 `json:"ALLSKY_SFC_SW_DWN"`
				} `json:"parameter"`
			}{
				Parameter: struct {
					AllSkyInsolation map[string]float64 `json:"ALLSKY_SFC_SW_DWN"`
				}{
					AllSkyInsolation: map[string]float64{
						"01": 5.0, "02": 5.5, "03": 6.0, "04": 6.5,
						"05": 7.0, "06": 7.5, "07": 7.0, "08": 6.5,
						"09": 6.0, "10": 5.5, "11": 5.0, "12": 4.8,
					},
				},
			},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	// Create service with short cache TTL for testing
	service := &solarDataService{
		apiURL: server.URL,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
		cache: &solarDataCache{
			entries: make(map[string]*solarCacheEntry),
			ttl:     100 * time.Millisecond, // Short TTL for testing
		},
	}

	ctx := context.Background()

	// First request - should hit API
	irradiance1, err := service.GetSolarIrradiance(ctx, coords)
	if err != nil {
		t.Fatalf("First request failed: %v", err)
	}

	if requestCount != 1 {
		t.Errorf("Expected 1 API request, got %d", requestCount)
	}

	// Second request - should use cache
	irradiance2, err := service.GetSolarIrradiance(ctx, coords)
	if err != nil {
		t.Fatalf("Second request failed: %v", err)
	}

	if requestCount != 1 {
		t.Errorf("Expected 1 API request (cached), got %d", requestCount)
	}

	if irradiance1 != irradiance2 {
		t.Errorf("Cached value mismatch: %.2f != %.2f", irradiance1, irradiance2)
	}

	// Wait for cache to expire
	time.Sleep(150 * time.Millisecond)

	// Third request - should hit API again after cache expiry
	irradiance3, err := service.GetSolarIrradiance(ctx, coords)
	if err != nil {
		t.Fatalf("Third request failed: %v", err)
	}

	if requestCount != 2 {
		t.Errorf("Expected 2 API requests (cache expired), got %d", requestCount)
	}

	if irradiance1 != irradiance3 {
		t.Errorf("Value mismatch after cache expiry: %.2f != %.2f", irradiance1, irradiance3)
	}
}

func TestSolarDataRetryLogic(t *testing.T) {
	coords := models.Coordinates{
		Latitude:  37.7749,
		Longitude: -122.4194,
	}

	// Create mock server that fails first 2 times, then succeeds
	attemptCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attemptCount++
		if attemptCount < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		response := nasaPowerResponse{
			Properties: struct {
				Parameter struct {
					AllSkyInsolation map[string]float64 `json:"ALLSKY_SFC_SW_DWN"`
				} `json:"parameter"`
			}{
				Parameter: struct {
					AllSkyInsolation map[string]float64 `json:"ALLSKY_SFC_SW_DWN"`
				}{
					AllSkyInsolation: map[string]float64{
						"01": 5.0, "02": 5.5, "03": 6.0, "04": 6.5,
						"05": 7.0, "06": 7.5, "07": 7.0, "08": 6.5,
						"09": 6.0, "10": 5.5, "11": 5.0, "12": 4.8,
					},
				},
			},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	// Create service
	service := &solarDataService{
		apiURL: server.URL,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
		cache: &solarDataCache{
			entries: make(map[string]*solarCacheEntry),
			ttl:     30 * 24 * time.Hour,
		},
	}

	ctx := context.Background()

	// Should succeed after retries
	irradiance, err := service.GetSolarIrradiance(ctx, coords)
	if err != nil {
		t.Fatalf("Expected success after retries, got error: %v", err)
	}

	if attemptCount != 3 {
		t.Errorf("Expected 3 attempts, got %d", attemptCount)
	}

	if irradiance < 5.0 || irradiance > 7.0 {
		t.Errorf("Unexpected irradiance value: %.2f", irradiance)
	}
}

func TestSolarDataRetryFailure(t *testing.T) {
	coords := models.Coordinates{
		Latitude:  37.7749,
		Longitude: -122.4194,
	}

	// Create mock server that always fails
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	// Create service
	service := &solarDataService{
		apiURL: server.URL,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
		cache: &solarDataCache{
			entries: make(map[string]*solarCacheEntry),
			ttl:     30 * 24 * time.Hour,
		},
	}

	ctx := context.Background()

	// Should fail after max retries
	_, err := service.GetSolarIrradiance(ctx, coords)
	if err == nil {
		t.Error("Expected error after max retries, got nil")
	}
}

func TestSolarDataContextCancellation(t *testing.T) {
	coords := models.Coordinates{
		Latitude:  37.7749,
		Longitude: -122.4194,
	}

	// Create mock server with delay
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		response := nasaPowerResponse{
			Properties: struct {
				Parameter struct {
					AllSkyInsolation map[string]float64 `json:"ALLSKY_SFC_SW_DWN"`
				} `json:"parameter"`
			}{
				Parameter: struct {
					AllSkyInsolation map[string]float64 `json:"ALLSKY_SFC_SW_DWN"`
				}{
					AllSkyInsolation: map[string]float64{
						"01": 5.0, "02": 5.5, "03": 6.0, "04": 6.5,
						"05": 7.0, "06": 7.5, "07": 7.0, "08": 6.5,
						"09": 6.0, "10": 5.5, "11": 5.0, "12": 4.8,
					},
				},
			},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	// Create service
	service := &solarDataService{
		apiURL: server.URL,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
		cache: &solarDataCache{
			entries: make(map[string]*solarCacheEntry),
			ttl:     30 * 24 * time.Hour,
		},
	}

	// Create context with short timeout
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	// Should fail due to context cancellation
	_, err := service.GetSolarIrradiance(ctx, coords)
	if err == nil {
		t.Error("Expected error due to context cancellation, got nil")
	}
}

func TestSolarCacheKey(t *testing.T) {
	tests := []struct {
		name   string
		coords models.Coordinates
		want   string
	}{
		{
			name: "positive coordinates",
			coords: models.Coordinates{
				Latitude:  37.7749,
				Longitude: -122.4194,
			},
			want: "37.77,-122.42",
		},
		{
			name: "negative coordinates",
			coords: models.Coordinates{
				Latitude:  -33.8688,
				Longitude: 151.2093,
			},
			want: "-33.87,151.21",
		},
		{
			name: "zero coordinates",
			coords: models.Coordinates{
				Latitude:  0.0,
				Longitude: 0.0,
			},
			want: "0.00,0.00",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := solarCacheKey(tt.coords)
			if got != tt.want {
				t.Errorf("solarCacheKey() = %v, want %v", got, tt.want)
			}
		})
	}
}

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

func TestWeatherService_GetCurrentWeather(t *testing.T) {
	tests := []struct {
		name           string
		coords         models.Coordinates
		mockResponse   openWeatherMapResponse
		mockStatusCode int
		wantErr        bool
		wantCloudCover float64
		wantWindSpeed  float64
		wantTemp       float64
	}{
		{
			name: "successful weather fetch",
			coords: models.Coordinates{
				Latitude:  37.7749,
				Longitude: -122.4194,
			},
			mockResponse: openWeatherMapResponse{
				Clouds: struct {
					All float64 `json:"all"`
				}{All: 45.0},
				Wind: struct {
					Speed float64 `json:"speed"`
				}{Speed: 7.2},
				Main: struct {
					Temp float64 `json:"temp"`
				}{Temp: 18.5},
			},
			mockStatusCode: http.StatusOK,
			wantErr:        false,
			wantCloudCover: 45.0,
			wantWindSpeed:  7.2,
			wantTemp:       18.5,
		},
		{
			name: "zero cloud cover and wind",
			coords: models.Coordinates{
				Latitude:  40.7128,
				Longitude: -74.0060,
			},
			mockResponse: openWeatherMapResponse{
				Clouds: struct {
					All float64 `json:"all"`
				}{All: 0.0},
				Wind: struct {
					Speed float64 `json:"speed"`
				}{Speed: 0.0},
				Main: struct {
					Temp float64 `json:"temp"`
				}{Temp: 22.0},
			},
			mockStatusCode: http.StatusOK,
			wantErr:        false,
			wantCloudCover: 0.0,
			wantWindSpeed:  0.0,
			wantTemp:       22.0,
		},
		{
			name: "100% cloud cover",
			coords: models.Coordinates{
				Latitude:  51.5074,
				Longitude: -0.1278,
			},
			mockResponse: openWeatherMapResponse{
				Clouds: struct {
					All float64 `json:"all"`
				}{All: 100.0},
				Wind: struct {
					Speed float64 `json:"speed"`
				}{Speed: 12.5},
				Main: struct {
					Temp float64 `json:"temp"`
				}{Temp: 15.0},
			},
			mockStatusCode: http.StatusOK,
			wantErr:        false,
			wantCloudCover: 100.0,
			wantWindSpeed:  12.5,
			wantTemp:       15.0,
		},
		{
			name: "API error response",
			coords: models.Coordinates{
				Latitude:  0.0,
				Longitude: 0.0,
			},
			mockResponse: openWeatherMapResponse{
				Cod:     "404",
				Message: "city not found",
			},
			mockStatusCode: http.StatusNotFound,
			wantErr:        true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create mock server
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Verify request parameters
				lat := r.URL.Query().Get("lat")
				lon := r.URL.Query().Get("lon")
				if lat == "" || lon == "" {
					t.Error("missing lat or lon parameter")
				}

				w.WriteHeader(tt.mockStatusCode)
				json.NewEncoder(w).Encode(tt.mockResponse)
			}))
			defer server.Close()

			// Set environment variables
			os.Setenv("WEATHER_API_KEY", "test_api_key")
			os.Setenv("WEATHER_API_URL", server.URL)
			defer os.Unsetenv("WEATHER_API_KEY")
			defer os.Unsetenv("WEATHER_API_URL")

			// Create service
			service := NewWeatherService()

			// Execute test
			ctx := context.Background()
			weather, err := service.GetCurrentWeather(ctx, tt.coords)

			// Check error expectation
			if (err != nil) != tt.wantErr {
				t.Errorf("GetCurrentWeather() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			// If we expect an error, we're done
			if tt.wantErr {
				return
			}

			// Verify weather data
			if weather == nil {
				t.Fatal("expected weather data, got nil")
			}

			if weather.CloudCover != tt.wantCloudCover {
				t.Errorf("CloudCover = %v, want %v", weather.CloudCover, tt.wantCloudCover)
			}

			if weather.CurrentWindSpeed != tt.wantWindSpeed {
				t.Errorf("CurrentWindSpeed = %v, want %v", weather.CurrentWindSpeed, tt.wantWindSpeed)
			}

			if weather.Temperature != tt.wantTemp {
				t.Errorf("Temperature = %v, want %v", weather.Temperature, tt.wantTemp)
			}
		})
	}
}

func TestWeatherService_GetCloudCover(t *testing.T) {
	// Create mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := openWeatherMapResponse{
			Clouds: struct {
				All float64 `json:"all"`
			}{All: 65.0},
			Wind: struct {
				Speed float64 `json:"speed"`
			}{Speed: 5.0},
			Main: struct {
				Temp float64 `json:"temp"`
			}{Temp: 20.0},
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	// Set environment variables
	os.Setenv("WEATHER_API_KEY", "test_api_key")
	os.Setenv("WEATHER_API_URL", server.URL)
	defer os.Unsetenv("WEATHER_API_KEY")
	defer os.Unsetenv("WEATHER_API_URL")

	// Create service
	service := NewWeatherService()

	// Execute test
	ctx := context.Background()
	coords := models.Coordinates{Latitude: 37.7749, Longitude: -122.4194}
	cloudCover, err := service.GetCloudCover(ctx, coords)

	if err != nil {
		t.Fatalf("GetCloudCover() error = %v", err)
	}

	if cloudCover != 65.0 {
		t.Errorf("GetCloudCover() = %v, want 65.0", cloudCover)
	}
}

func TestWeatherService_GetRealTimeWindSpeed(t *testing.T) {
	// Create mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := openWeatherMapResponse{
			Clouds: struct {
				All float64 `json:"all"`
			}{All: 30.0},
			Wind: struct {
				Speed float64 `json:"speed"`
			}{Speed: 8.5},
			Main: struct {
				Temp float64 `json:"temp"`
			}{Temp: 25.0},
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	// Set environment variables
	os.Setenv("WEATHER_API_KEY", "test_api_key")
	os.Setenv("WEATHER_API_URL", server.URL)
	defer os.Unsetenv("WEATHER_API_KEY")
	defer os.Unsetenv("WEATHER_API_URL")

	// Create service
	service := NewWeatherService()

	// Execute test
	ctx := context.Background()
	coords := models.Coordinates{Latitude: 40.7128, Longitude: -74.0060}
	windSpeed, err := service.GetRealTimeWindSpeed(ctx, coords)

	if err != nil {
		t.Fatalf("GetRealTimeWindSpeed() error = %v", err)
	}

	if windSpeed != 8.5 {
		t.Errorf("GetRealTimeWindSpeed() = %v, want 8.5", windSpeed)
	}
}

func TestWeatherService_Caching(t *testing.T) {
	callCount := 0

	// Create mock server that counts calls
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		response := openWeatherMapResponse{
			Clouds: struct {
				All float64 `json:"all"`
			}{All: 50.0},
			Wind: struct {
				Speed float64 `json:"speed"`
			}{Speed: 6.0},
			Main: struct {
				Temp float64 `json:"temp"`
			}{Temp: 20.0},
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	// Set environment variables with short TTL for testing
	os.Setenv("WEATHER_API_KEY", "test_api_key")
	os.Setenv("WEATHER_API_URL", server.URL)
	os.Setenv("CACHE_WEATHER_TTL", "2") // 2 seconds
	defer os.Unsetenv("WEATHER_API_KEY")
	defer os.Unsetenv("WEATHER_API_URL")
	defer os.Unsetenv("CACHE_WEATHER_TTL")

	// Create service
	service := NewWeatherService()

	ctx := context.Background()
	coords := models.Coordinates{Latitude: 37.7749, Longitude: -122.4194}

	// First call - should hit API
	_, err := service.GetCurrentWeather(ctx, coords)
	if err != nil {
		t.Fatalf("First call error = %v", err)
	}

	if callCount != 1 {
		t.Errorf("Expected 1 API call, got %d", callCount)
	}

	// Second call - should use cache
	_, err = service.GetCurrentWeather(ctx, coords)
	if err != nil {
		t.Fatalf("Second call error = %v", err)
	}

	if callCount != 1 {
		t.Errorf("Expected 1 API call (cached), got %d", callCount)
	}

	// Wait for cache to expire
	time.Sleep(3 * time.Second)

	// Third call - should hit API again
	_, err = service.GetCurrentWeather(ctx, coords)
	if err != nil {
		t.Fatalf("Third call error = %v", err)
	}

	if callCount != 2 {
		t.Errorf("Expected 2 API calls (cache expired), got %d", callCount)
	}
}

func TestWeatherService_MissingAPIKey(t *testing.T) {
	// Ensure API key is not set
	os.Unsetenv("WEATHER_API_KEY")

	// Create service
	service := NewWeatherService()

	// Execute test
	ctx := context.Background()
	coords := models.Coordinates{Latitude: 37.7749, Longitude: -122.4194}
	_, err := service.GetCurrentWeather(ctx, coords)

	if err == nil {
		t.Error("Expected error for missing API key, got nil")
	}

	if err != nil && err.Error() != "weather API key not configured" {
		t.Errorf("Expected 'weather API key not configured' error, got: %v", err)
	}
}

func TestWeatherService_ContextCancellation(t *testing.T) {
	// Create mock server with delay
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		response := openWeatherMapResponse{
			Clouds: struct {
				All float64 `json:"all"`
			}{All: 50.0},
			Wind: struct {
				Speed float64 `json:"speed"`
			}{Speed: 6.0},
			Main: struct {
				Temp float64 `json:"temp"`
			}{Temp: 20.0},
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	// Set environment variables
	os.Setenv("WEATHER_API_KEY", "test_api_key")
	os.Setenv("WEATHER_API_URL", server.URL)
	defer os.Unsetenv("WEATHER_API_KEY")
	defer os.Unsetenv("WEATHER_API_URL")

	// Create service
	service := NewWeatherService()

	// Create context with short timeout
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	coords := models.Coordinates{Latitude: 37.7749, Longitude: -122.4194}
	_, err := service.GetCurrentWeather(ctx, coords)

	if err == nil {
		t.Error("Expected error for context cancellation, got nil")
	}
}

func TestWeatherCache_CacheKey(t *testing.T) {
	tests := []struct {
		name   string
		coords models.Coordinates
		want   string
	}{
		{
			name:   "positive coordinates",
			coords: models.Coordinates{Latitude: 37.7749, Longitude: -122.4194},
			want:   "37.7749,-122.4194",
		},
		{
			name:   "negative coordinates",
			coords: models.Coordinates{Latitude: -33.8688, Longitude: 151.2093},
			want:   "-33.8688,151.2093",
		},
		{
			name:   "zero coordinates",
			coords: models.Coordinates{Latitude: 0.0, Longitude: 0.0},
			want:   "0.0000,0.0000",
		},
		{
			name:   "high precision rounded",
			coords: models.Coordinates{Latitude: 37.774912345, Longitude: -122.419412345},
			want:   "37.7749,-122.4194",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cacheKey(tt.coords)
			if got != tt.want {
				t.Errorf("cacheKey() = %v, want %v", got, tt.want)
			}
		})
	}
}

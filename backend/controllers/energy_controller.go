package controllers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"stratos-power-backend/backend/models"
	"stratos-power-backend/backend/services"
)

// EnergyController handles energy estimation endpoints
type EnergyController struct {
	solarService          services.SolarService
	windService           services.WindService
	forecastService       services.ForecastService
	recommendationService *services.RecommendationService
	geocodingService      services.GeocodingService
}

// NewEnergyController creates a new energy controller instance
func NewEnergyController(
	solarService services.SolarService,
	windService services.WindService,
	forecastService services.ForecastService,
	recommendationService *services.RecommendationService,
	geocodingService services.GeocodingService,
) *EnergyController {
	return &EnergyController{
		solarService:          solarService,
		windService:           windService,
		forecastService:       forecastService,
		recommendationService: recommendationService,
		geocodingService:      geocodingService,
	}
}

// HandleGetEnergy handles GET /api/energy endpoint
// Query parameters: lat, lng, solar_area, solar_efficiency, wind_diameter, wind_efficiency, wind_height
func (c *EnergyController) HandleGetEnergy(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	// Parse and validate query parameters
	params, err := c.parseQueryParameters(r)
	if err != nil {
		c.sendErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	// Get location name via reverse geocoding
	locationName := ""
	if location, err := c.geocodingService.ReverseGeocode(ctx, params.Location); err == nil {
		locationName = location.Name
	}
	// If reverse geocoding fails, continue with empty name

	// Calculate solar energy
	solarReq := services.SolarEnergyRequest{
		Location: params.Location,
		Config:   params.SolarConfig,
	}
	solarResp, err := c.solarService.CalculateSolarEnergy(ctx, solarReq)
	if err != nil {
		c.sendErrorResponse(w, http.StatusInternalServerError, "Failed to calculate solar energy: "+err.Error())
		return
	}

	// Calculate wind energy
	windReq := services.WindEnergyRequest{
		Location: params.Location,
		Config:   params.WindConfig,
	}
	windResp, err := c.windService.CalculateWindEnergy(ctx, windReq)
	if err != nil {
		c.sendErrorResponse(w, http.StatusInternalServerError, "Failed to calculate wind energy: "+err.Error())
		return
	}

	// Generate combined forecast
	forecastReq := services.ForecastRequest{
		Location:         params.Location,
		SolarConfig:      params.SolarConfig,
		WindConfig:       params.WindConfig,
		BaselineSolarKWh: solarResp.Estimate.FinalOutput,
		BaselineWindKWh:  windResp.Estimate.FinalOutput,
	}
	monthlyForecast, err := c.forecastService.GenerateCombinedForecast(ctx, forecastReq)
	if err != nil {
		c.sendErrorResponse(w, http.StatusInternalServerError, "Failed to generate forecast: "+err.Error())
		return
	}

	// Generate recommendation
	recommendation, err := c.recommendationService.GenerateRecommendation(ctx, solarResp.Estimate, windResp.Estimate)
	if err != nil {
		c.sendErrorResponse(w, http.StatusInternalServerError, "Failed to generate recommendation: "+err.Error())
		return
	}

	// Determine data quality indicators
	dataQuality := models.DataQualityIndicators{
		SolarDataType:        "historical",
		WindDataType:         "historical",
		SolarConfidenceLevel: "high",
		WindConfidenceLevel:  "medium",
		WeatherDataAvailable: true,
		LastUpdated:          time.Now().Format(time.RFC3339),
	}

	// Assemble complete energy estimate response
	response := models.EnergyEstimate{
		Location: models.Location{
			Coordinates: params.Location,
			Name:        locationName,
		},
		Solar:            solarResp.Estimate,
		Wind:             windResp.Estimate,
		MonthlyForecast:  monthlyForecast,
		Recommendation:   *recommendation,
		SolarAssumptions: solarResp.Assumptions,
		WindAssumptions:  windResp.Assumptions,
		DataQuality:      dataQuality,
	}

	// Send JSON response
	c.sendJSONResponse(w, http.StatusOK, response)
}

// queryParameters holds parsed query parameters
type queryParameters struct {
	Location    models.Coordinates
	SolarConfig models.SolarConfig
	WindConfig  models.WindConfig
}

// parseQueryParameters parses and validates query parameters from the request
func (c *EnergyController) parseQueryParameters(r *http.Request) (*queryParameters, error) {
	query := r.URL.Query()

	// Parse required coordinates
	lat, err := c.parseFloat(query.Get("lat"), "lat")
	if err != nil {
		return nil, err
	}
	lng, err := c.parseFloat(query.Get("lng"), "lng")
	if err != nil {
		return nil, err
	}

	// Validate coordinates
	if err := services.ValidateCoordinates(lat, lng); err != nil {
		return nil, err
	}

	// Parse optional solar parameters with defaults
	solarArea := c.parseFloatWithDefault(query.Get("solar_area"), 20.0)
	solarEfficiency := c.parseFloatWithDefault(query.Get("solar_efficiency"), 18.0)
	solarLossFactor := c.parseFloatWithDefault(query.Get("solar_loss_factor"), 0.75)

	// Validate solar parameters if provided
	if query.Get("solar_area") != "" || query.Get("solar_efficiency") != "" {
		if err := services.ValidateSolarParameters(solarArea, solarEfficiency); err != nil {
			return nil, err
		}
	}
	if query.Get("solar_loss_factor") != "" {
		if err := services.ValidateSystemLossFactor(solarLossFactor); err != nil {
			return nil, err
		}
	}

	// Parse optional wind parameters with defaults
	windDiameter := c.parseFloatWithDefault(query.Get("wind_diameter"), 10.0)
	windEfficiency := c.parseFloatWithDefault(query.Get("wind_efficiency"), 35.0)
	windHeight := c.parseFloatWithDefault(query.Get("wind_height"), 10.0)
	windRatedPower := c.parseFloatWithDefault(query.Get("wind_rated_power"), 0.0)
	windCapacityFactor := c.parseFloatWithDefault(query.Get("wind_capacity_factor"), 0.0)

	// Validate wind parameters if provided
	if query.Get("wind_diameter") != "" || query.Get("wind_efficiency") != "" || query.Get("wind_height") != "" {
		if err := services.ValidateWindParameters(windDiameter, windEfficiency, windHeight); err != nil {
			return nil, err
		}
	}
	if query.Get("wind_capacity_factor") != "" && windCapacityFactor != 0 {
		if err := services.ValidateCapacityFactor(windCapacityFactor); err != nil {
			return nil, err
		}
	}

	return &queryParameters{
		Location: models.Coordinates{
			Latitude:  lat,
			Longitude: lng,
		},
		SolarConfig: models.SolarConfig{
			PanelArea:        solarArea,
			Efficiency:       solarEfficiency,
			SystemLossFactor: solarLossFactor,
		},
		WindConfig: models.WindConfig{
			RotorDiameter:  windDiameter,
			Efficiency:     windEfficiency,
			HubHeight:      windHeight,
			RatedPower:     windRatedPower,
			CapacityFactor: windCapacityFactor,
		},
	}, nil
}

// parseFloat parses a string to float64 and returns an error if invalid
func (c *EnergyController) parseFloat(value, paramName string) (float64, error) {
	if value == "" {
		return 0, &services.ValidationError{
			Field:   paramName,
			Message: "is required",
		}
	}
	result, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, &services.ValidationError{
			Field:   paramName,
			Message: "must be a valid number",
		}
	}
	return result, nil
}

// parseFloatWithDefault parses a string to float64 or returns default if empty
func (c *EnergyController) parseFloatWithDefault(value string, defaultValue float64) float64 {
	if value == "" {
		return defaultValue
	}
	result, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return defaultValue
	}
	return result
}

// sendJSONResponse sends a JSON response with the given status code
func (c *EnergyController) sendJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		// Log error but don't send another response
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// sendErrorResponse sends an error response with the given status code and message
func (c *EnergyController) sendErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	errorResponse := map[string]string{
		"error": message,
	}
	json.NewEncoder(w).Encode(errorResponse)
}

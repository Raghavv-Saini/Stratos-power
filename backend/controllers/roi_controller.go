package controllers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"stratos-power-backend/backend/services"
)

// ROIController handles ROI calculation endpoints
type ROIController struct {
	roiService services.ROIService
}

// NewROIController creates a new ROI controller instance
func NewROIController(roiService services.ROIService) *ROIController {
	return &ROIController{
		roiService: roiService,
	}
}

// HandleCalculateROI handles POST /api/roi endpoint
// Request body: monthly_energy_output, installation_cost, electricity_rate
func (c *ROIController) HandleCalculateROI(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	// Parse request body
	var reqBody struct {
		MonthlyEnergyOutput float64 `json:"monthly_energy_output"`
		InstallationCost    float64 `json:"installation_cost"`
		ElectricityRate     float64 `json:"electricity_rate"`
	}

	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		c.sendErrorResponse(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	// Create ROI request
	roiReq := services.ROIRequest{
		MonthlyEnergyOutput: reqBody.MonthlyEnergyOutput,
		InstallationCost:    reqBody.InstallationCost,
		ElectricityRate:     reqBody.ElectricityRate,
	}

	// Validate request parameters
	if err := services.ValidateROIRequest(roiReq); err != nil {
		c.sendErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	// Call ROI Calculator Service
	roiAnalysis, err := c.roiService.CalculateROI(ctx, roiReq)
	if err != nil {
		c.sendErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	// Return JSON response with payback period and savings
	c.sendJSONResponse(w, http.StatusOK, roiAnalysis)
}

// sendJSONResponse sends a JSON response with the given status code
func (c *ROIController) sendJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		// Log error but don't send another response
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// sendErrorResponse sends an error response with the given status code and message
func (c *ROIController) sendErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	errorResponse := map[string]string{
		"error": message,
	}
	json.NewEncoder(w).Encode(errorResponse)
}

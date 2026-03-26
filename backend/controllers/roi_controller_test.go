package controllers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"stratos-power-backend/backend/models"
	"stratos-power-backend/backend/services"
)

// mockROIService is a mock implementation of ROIService for testing
type mockROIService struct {
	calculateROIFunc func(ctx context.Context, req services.ROIRequest) (*models.ROIAnalysis, error)
}

func (m *mockROIService) CalculateROI(ctx context.Context, req services.ROIRequest) (*models.ROIAnalysis, error) {
	if m.calculateROIFunc != nil {
		return m.calculateROIFunc(ctx, req)
	}
	return &models.ROIAnalysis{
		PaybackPeriod:  8.33,
		MonthlySavings: 60.00,
		AnnualSavings:  720.00,
	}, nil
}

func TestHandleCalculateROI_Success(t *testing.T) {
	// Create mock service
	mockService := &mockROIService{
		calculateROIFunc: func(ctx context.Context, req services.ROIRequest) (*models.ROIAnalysis, error) {
			return &models.ROIAnalysis{
				PaybackPeriod:  8.33,
				MonthlySavings: 60.00,
				AnnualSavings:  720.00,
			}, nil
		},
	}

	// Create controller
	controller := NewROIController(mockService)

	// Create request body
	reqBody := map[string]float64{
		"monthly_energy_output": 500.0,
		"installation_cost":     15000.0,
		"electricity_rate":      0.12,
	}
	bodyBytes, _ := json.Marshal(reqBody)

	// Create HTTP request
	req := httptest.NewRequest(http.MethodPost, "/api/roi", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	// Create response recorder
	w := httptest.NewRecorder()

	// Call handler
	controller.HandleCalculateROI(w, req)

	// Check status code
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	// Parse response
	var response models.ROIAnalysis
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	// Verify response values
	if response.PaybackPeriod != 8.33 {
		t.Errorf("Expected payback period 8.33, got %.2f", response.PaybackPeriod)
	}
	if response.MonthlySavings != 60.00 {
		t.Errorf("Expected monthly savings 60.00, got %.2f", response.MonthlySavings)
	}
	if response.AnnualSavings != 720.00 {
		t.Errorf("Expected annual savings 720.00, got %.2f", response.AnnualSavings)
	}
}

func TestHandleCalculateROI_InvalidJSON(t *testing.T) {
	// Create mock service
	mockService := &mockROIService{}

	// Create controller
	controller := NewROIController(mockService)

	// Create invalid JSON request
	req := httptest.NewRequest(http.MethodPost, "/api/roi", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")

	// Create response recorder
	w := httptest.NewRecorder()

	// Call handler
	controller.HandleCalculateROI(w, req)

	// Check status code
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status code %d, got %d", http.StatusBadRequest, w.Code)
	}

	// Parse error response
	var errorResp map[string]string
	if err := json.NewDecoder(w.Body).Decode(&errorResp); err != nil {
		t.Fatalf("Failed to decode error response: %v", err)
	}

	// Verify error message exists
	if _, ok := errorResp["error"]; !ok {
		t.Error("Expected error field in response")
	}
}

func TestHandleCalculateROI_InvalidInstallationCost(t *testing.T) {
	// Create mock service
	mockService := &mockROIService{}

	// Create controller
	controller := NewROIController(mockService)

	// Create request with invalid installation cost
	reqBody := map[string]float64{
		"monthly_energy_output": 500.0,
		"installation_cost":     -1000.0, // Invalid: negative
		"electricity_rate":      0.12,
	}
	bodyBytes, _ := json.Marshal(reqBody)

	// Create HTTP request
	req := httptest.NewRequest(http.MethodPost, "/api/roi", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	// Create response recorder
	w := httptest.NewRecorder()

	// Call handler
	controller.HandleCalculateROI(w, req)

	// Check status code
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status code %d, got %d", http.StatusBadRequest, w.Code)
	}

	// Parse error response
	var errorResp map[string]string
	if err := json.NewDecoder(w.Body).Decode(&errorResp); err != nil {
		t.Fatalf("Failed to decode error response: %v", err)
	}

	// Verify error message exists
	if _, ok := errorResp["error"]; !ok {
		t.Error("Expected error field in response")
	}
}

func TestHandleCalculateROI_InvalidElectricityRate(t *testing.T) {
	// Create mock service
	mockService := &mockROIService{}

	// Create controller
	controller := NewROIController(mockService)

	// Create request with invalid electricity rate
	reqBody := map[string]float64{
		"monthly_energy_output": 500.0,
		"installation_cost":     15000.0,
		"electricity_rate":      0.0, // Invalid: zero
	}
	bodyBytes, _ := json.Marshal(reqBody)

	// Create HTTP request
	req := httptest.NewRequest(http.MethodPost, "/api/roi", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	// Create response recorder
	w := httptest.NewRecorder()

	// Call handler
	controller.HandleCalculateROI(w, req)

	// Check status code
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status code %d, got %d", http.StatusBadRequest, w.Code)
	}

	// Parse error response
	var errorResp map[string]string
	if err := json.NewDecoder(w.Body).Decode(&errorResp); err != nil {
		t.Fatalf("Failed to decode error response: %v", err)
	}

	// Verify error message exists
	if _, ok := errorResp["error"]; !ok {
		t.Error("Expected error field in response")
	}
}

func TestHandleCalculateROI_NegativeEnergyOutput(t *testing.T) {
	// Create mock service
	mockService := &mockROIService{}

	// Create controller
	controller := NewROIController(mockService)

	// Create request with negative energy output
	reqBody := map[string]float64{
		"monthly_energy_output": -100.0, // Invalid: negative
		"installation_cost":     15000.0,
		"electricity_rate":      0.12,
	}
	bodyBytes, _ := json.Marshal(reqBody)

	// Create HTTP request
	req := httptest.NewRequest(http.MethodPost, "/api/roi", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	// Create response recorder
	w := httptest.NewRecorder()

	// Call handler
	controller.HandleCalculateROI(w, req)

	// Check status code
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status code %d, got %d", http.StatusBadRequest, w.Code)
	}

	// Parse error response
	var errorResp map[string]string
	if err := json.NewDecoder(w.Body).Decode(&errorResp); err != nil {
		t.Fatalf("Failed to decode error response: %v", err)
	}

	// Verify error message exists
	if _, ok := errorResp["error"]; !ok {
		t.Error("Expected error field in response")
	}
}

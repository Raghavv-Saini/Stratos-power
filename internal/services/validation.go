package services

import (
	"fmt"
)

// ValidationError represents a validation error with a descriptive message
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// ValidateCoordinates validates latitude and longitude values
// Latitude must be between -90 and 90
// Longitude must be between -180 and 180
func ValidateCoordinates(lat, lng float64) error {
	if lat < -90 || lat > 90 {
		return &ValidationError{
			Field:   "latitude",
			Message: fmt.Sprintf("must be between -90 and 90, got %.6f", lat),
		}
	}
	if lng < -180 || lng > 180 {
		return &ValidationError{
			Field:   "longitude",
			Message: fmt.Sprintf("must be between -180 and 180, got %.6f", lng),
		}
	}
	return nil
}

// ValidateSolarParameters validates solar panel configuration parameters
// Area must be greater than 0
// Efficiency must be between 0 and 100
func ValidateSolarParameters(area, efficiency float64) error {
	if area <= 0 {
		return &ValidationError{
			Field:   "solar_area",
			Message: fmt.Sprintf("must be greater than 0, got %.2f", area),
		}
	}
	if efficiency < 0 || efficiency > 100 {
		return &ValidationError{
			Field:   "solar_efficiency",
			Message: fmt.Sprintf("must be between 0 and 100, got %.2f", efficiency),
		}
	}
	return nil
}

// ValidateWindParameters validates wind turbine configuration parameters
// Diameter must be greater than 0
// Efficiency must be between 0 and 100
// Height must be greater than 0
func ValidateWindParameters(diameter, efficiency, height float64) error {
	if diameter <= 0 {
		return &ValidationError{
			Field:   "wind_diameter",
			Message: fmt.Sprintf("must be greater than 0, got %.2f", diameter),
		}
	}
	if efficiency < 0 || efficiency > 100 {
		return &ValidationError{
			Field:   "wind_efficiency",
			Message: fmt.Sprintf("must be between 0 and 100, got %.2f", efficiency),
		}
	}
	if height <= 0 {
		return &ValidationError{
			Field:   "wind_height",
			Message: fmt.Sprintf("must be greater than 0, got %.2f", height),
		}
	}
	return nil
}

// ValidateROIParameters validates ROI calculation parameters
// Cost must be greater than 0
// Rate must be greater than 0
func ValidateROIParameters(cost, rate float64) error {
	if cost <= 0 {
		return &ValidationError{
			Field:   "installation_cost",
			Message: fmt.Sprintf("must be greater than 0, got %.2f", cost),
		}
	}
	if rate <= 0 {
		return &ValidationError{
			Field:   "electricity_rate",
			Message: fmt.Sprintf("must be greater than 0, got %.4f", rate),
		}
	}
	return nil
}

// ValidateSystemLossFactor validates solar system loss factor
// Must be between 0.70 and 0.80
func ValidateSystemLossFactor(factor float64) error {
	if factor < 0.70 || factor > 0.80 {
		return &ValidationError{
			Field:   "system_loss_factor",
			Message: fmt.Sprintf("must be between 0.70 and 0.80, got %.2f", factor),
		}
	}
	return nil
}

// ValidateCapacityFactor validates wind turbine capacity factor
// Must be between 0.2 and 0.4
func ValidateCapacityFactor(factor float64) error {
	if factor < 0.2 || factor > 0.4 {
		return &ValidationError{
			Field:   "capacity_factor",
			Message: fmt.Sprintf("must be between 0.2 and 0.4, got %.2f", factor),
		}
	}
	return nil
}

// ValidatePositiveValue validates that a value is positive
func ValidatePositiveValue(field string, value float64) error {
	if value <= 0 {
		return &ValidationError{
			Field:   field,
			Message: fmt.Sprintf("must be greater than 0, got %.2f", value),
		}
	}
	return nil
}

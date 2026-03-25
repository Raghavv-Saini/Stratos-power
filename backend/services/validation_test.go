package services

import (
	"testing"
)

func TestValidateCoordinates(t *testing.T) {
	tests := []struct {
		name    string
		lat     float64
		lng     float64
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid coordinates",
			lat:     37.7749,
			lng:     -122.4194,
			wantErr: false,
		},
		{
			name:    "valid at boundaries",
			lat:     90.0,
			lng:     180.0,
			wantErr: false,
		},
		{
			name:    "valid at negative boundaries",
			lat:     -90.0,
			lng:     -180.0,
			wantErr: false,
		},
		{
			name:    "latitude too high",
			lat:     91.0,
			lng:     0.0,
			wantErr: true,
			errMsg:  "latitude",
		},
		{
			name:    "latitude too low",
			lat:     -91.0,
			lng:     0.0,
			wantErr: true,
			errMsg:  "latitude",
		},
		{
			name:    "longitude too high",
			lat:     0.0,
			lng:     181.0,
			wantErr: true,
			errMsg:  "longitude",
		},
		{
			name:    "longitude too low",
			lat:     0.0,
			lng:     -181.0,
			wantErr: true,
			errMsg:  "longitude",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCoordinates(tt.lat, tt.lng)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateCoordinates() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && err != nil {
				if verr, ok := err.(*ValidationError); ok {
					if verr.Field != tt.errMsg {
						t.Errorf("ValidateCoordinates() error field = %v, want %v", verr.Field, tt.errMsg)
					}
				}
			}
		})
	}
}

func TestValidateSolarParameters(t *testing.T) {
	tests := []struct {
		name       string
		area       float64
		efficiency float64
		wantErr    bool
		errField   string
	}{
		{
			name:       "valid parameters",
			area:       20.0,
			efficiency: 18.0,
			wantErr:    false,
		},
		{
			name:       "valid at boundaries",
			area:       0.1,
			efficiency: 0.0,
			wantErr:    false,
		},
		{
			name:       "valid max efficiency",
			area:       50.0,
			efficiency: 100.0,
			wantErr:    false,
		},
		{
			name:       "zero area",
			area:       0.0,
			efficiency: 18.0,
			wantErr:    true,
			errField:   "solar_area",
		},
		{
			name:       "negative area",
			area:       -5.0,
			efficiency: 18.0,
			wantErr:    true,
			errField:   "solar_area",
		},
		{
			name:       "negative efficiency",
			area:       20.0,
			efficiency: -1.0,
			wantErr:    true,
			errField:   "solar_efficiency",
		},
		{
			name:       "efficiency too high",
			area:       20.0,
			efficiency: 101.0,
			wantErr:    true,
			errField:   "solar_efficiency",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSolarParameters(tt.area, tt.efficiency)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateSolarParameters() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && err != nil {
				if verr, ok := err.(*ValidationError); ok {
					if verr.Field != tt.errField {
						t.Errorf("ValidateSolarParameters() error field = %v, want %v", verr.Field, tt.errField)
					}
				}
			}
		})
	}
}

func TestValidateWindParameters(t *testing.T) {
	tests := []struct {
		name       string
		diameter   float64
		efficiency float64
		height     float64
		wantErr    bool
		errField   string
	}{
		{
			name:       "valid parameters",
			diameter:   10.0,
			efficiency: 35.0,
			height:     10.0,
			wantErr:    false,
		},
		{
			name:       "valid at boundaries",
			diameter:   0.1,
			efficiency: 0.0,
			height:     0.1,
			wantErr:    false,
		},
		{
			name:       "valid max efficiency",
			diameter:   15.0,
			efficiency: 100.0,
			height:     30.0,
			wantErr:    false,
		},
		{
			name:       "zero diameter",
			diameter:   0.0,
			efficiency: 35.0,
			height:     10.0,
			wantErr:    true,
			errField:   "wind_diameter",
		},
		{
			name:       "negative diameter",
			diameter:   -5.0,
			efficiency: 35.0,
			height:     10.0,
			wantErr:    true,
			errField:   "wind_diameter",
		},
		{
			name:       "negative efficiency",
			diameter:   10.0,
			efficiency: -1.0,
			height:     10.0,
			wantErr:    true,
			errField:   "wind_efficiency",
		},
		{
			name:       "efficiency too high",
			diameter:   10.0,
			efficiency: 101.0,
			height:     10.0,
			wantErr:    true,
			errField:   "wind_efficiency",
		},
		{
			name:       "zero height",
			diameter:   10.0,
			efficiency: 35.0,
			height:     0.0,
			wantErr:    true,
			errField:   "wind_height",
		},
		{
			name:       "negative height",
			diameter:   10.0,
			efficiency: 35.0,
			height:     -5.0,
			wantErr:    true,
			errField:   "wind_height",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateWindParameters(tt.diameter, tt.efficiency, tt.height)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateWindParameters() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && err != nil {
				if verr, ok := err.(*ValidationError); ok {
					if verr.Field != tt.errField {
						t.Errorf("ValidateWindParameters() error field = %v, want %v", verr.Field, tt.errField)
					}
				}
			}
		})
	}
}

func TestValidateROIParameters(t *testing.T) {
	tests := []struct {
		name     string
		cost     float64
		rate     float64
		wantErr  bool
		errField string
	}{
		{
			name:    "valid parameters",
			cost:    15000.0,
			rate:    0.12,
			wantErr: false,
		},
		{
			name:    "valid small values",
			cost:    0.01,
			rate:    0.01,
			wantErr: false,
		},
		{
			name:     "zero cost",
			cost:     0.0,
			rate:     0.12,
			wantErr:  true,
			errField: "installation_cost",
		},
		{
			name:     "negative cost",
			cost:     -1000.0,
			rate:     0.12,
			wantErr:  true,
			errField: "installation_cost",
		},
		{
			name:     "zero rate",
			cost:     15000.0,
			rate:     0.0,
			wantErr:  true,
			errField: "electricity_rate",
		},
		{
			name:     "negative rate",
			cost:     15000.0,
			rate:     -0.12,
			wantErr:  true,
			errField: "electricity_rate",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateROIParameters(tt.cost, tt.rate)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateROIParameters() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && err != nil {
				if verr, ok := err.(*ValidationError); ok {
					if verr.Field != tt.errField {
						t.Errorf("ValidateROIParameters() error field = %v, want %v", verr.Field, tt.errField)
					}
				}
			}
		})
	}
}

func TestValidateSystemLossFactor(t *testing.T) {
	tests := []struct {
		name    string
		factor  float64
		wantErr bool
	}{
		{
			name:    "valid factor",
			factor:  0.75,
			wantErr: false,
		},
		{
			name:    "valid at lower boundary",
			factor:  0.70,
			wantErr: false,
		},
		{
			name:    "valid at upper boundary",
			factor:  0.80,
			wantErr: false,
		},
		{
			name:    "factor too low",
			factor:  0.69,
			wantErr: true,
		},
		{
			name:    "factor too high",
			factor:  0.81,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSystemLossFactor(tt.factor)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateSystemLossFactor() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateCapacityFactor(t *testing.T) {
	tests := []struct {
		name    string
		factor  float64
		wantErr bool
	}{
		{
			name:    "valid factor",
			factor:  0.30,
			wantErr: false,
		},
		{
			name:    "valid at lower boundary",
			factor:  0.20,
			wantErr: false,
		},
		{
			name:    "valid at upper boundary",
			factor:  0.40,
			wantErr: false,
		},
		{
			name:    "factor too low",
			factor:  0.19,
			wantErr: true,
		},
		{
			name:    "factor too high",
			factor:  0.41,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCapacityFactor(tt.factor)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateCapacityFactor() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidatePositiveValue(t *testing.T) {
	tests := []struct {
		name    string
		field   string
		value   float64
		wantErr bool
	}{
		{
			name:    "valid positive value",
			field:   "test_field",
			value:   10.0,
			wantErr: false,
		},
		{
			name:    "valid small positive value",
			field:   "test_field",
			value:   0.01,
			wantErr: false,
		},
		{
			name:    "zero value",
			field:   "test_field",
			value:   0.0,
			wantErr: true,
		},
		{
			name:    "negative value",
			field:   "test_field",
			value:   -5.0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePositiveValue(tt.field, tt.value)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidatePositiveValue() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidationError_Error(t *testing.T) {
	err := &ValidationError{
		Field:   "test_field",
		Message: "test message",
	}
	expected := "test_field: test message"
	if err.Error() != expected {
		t.Errorf("ValidationError.Error() = %v, want %v", err.Error(), expected)
	}
}

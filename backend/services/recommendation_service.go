package services

import (
	"context"
	"fmt"

	"stratos-power-backend/backend/models"
)

// RecommendationService provides renewable energy system recommendations
type RecommendationService struct{}

// NewRecommendationService creates a new recommendation service instance
func NewRecommendationService() *RecommendationService {
	return &RecommendationService{}
}

// GenerateRecommendation evaluates solar and wind viability and generates a recommendation
// Solar is viable when irradiance > 4.5 kWh/m²/day
// Wind is viable when average wind speed > 6 m/s
func (s *RecommendationService) GenerateRecommendation(ctx context.Context, solar models.SolarEstimate, wind models.WindEstimate) (*models.Recommendation, error) {
	// Define viability thresholds
	const (
		solarIrradianceThreshold = 4.5 // kWh/m²/day
		windSpeedThreshold       = 6.0 // m/s
	)

	// Evaluate viability
	solarViable := solar.Irradiance > solarIrradianceThreshold
	windViable := wind.AvgWindSpeed > windSpeedThreshold

	// Generate recommendation based on viability
	recommendation := &models.Recommendation{}

	switch {
	case solarViable && windViable:
		recommendation.Type = "hybrid"
		recommendation.Reasoning = fmt.Sprintf(
			"Both solar and wind resources are viable at this location. "+
				"Solar irradiance (%.2f kWh/m²/day) exceeds the threshold of %.1f kWh/m²/day, "+
				"and average wind speed (%.2f m/s) exceeds the threshold of %.1f m/s. "+
				"A hybrid system combining both technologies is recommended for maximum energy production and reliability.",
			solar.Irradiance, solarIrradianceThreshold, wind.AvgWindSpeed, windSpeedThreshold,
		)

	case solarViable && !windViable:
		recommendation.Type = "solar"
		recommendation.Reasoning = fmt.Sprintf(
			"Solar energy is the recommended option for this location. "+
				"Solar irradiance (%.2f kWh/m²/day) exceeds the threshold of %.1f kWh/m²/day, "+
				"while average wind speed (%.2f m/s) is below the threshold of %.1f m/s. "+
				"A solar-only installation would be most cost-effective.",
			solar.Irradiance, solarIrradianceThreshold, wind.AvgWindSpeed, windSpeedThreshold,
		)

	case !solarViable && windViable:
		recommendation.Type = "wind"
		recommendation.Reasoning = fmt.Sprintf(
			"Wind energy is the recommended option for this location. "+
				"Average wind speed (%.2f m/s) exceeds the threshold of %.1f m/s, "+
				"while solar irradiance (%.2f kWh/m²/day) is below the threshold of %.1f kWh/m²/day. "+
				"A wind-only installation would be most cost-effective.",
			wind.AvgWindSpeed, windSpeedThreshold, solar.Irradiance, solarIrradianceThreshold,
		)

	default: // neither viable
		recommendation.Type = "none"
		recommendation.Reasoning = fmt.Sprintf(
			"Renewable energy installation is not recommended for this location. "+
				"Solar irradiance (%.2f kWh/m²/day) is below the threshold of %.1f kWh/m²/day, "+
				"and average wind speed (%.2f m/s) is below the threshold of %.1f m/s. "+
				"The energy output would likely not justify the installation costs.",
			solar.Irradiance, solarIrradianceThreshold, wind.AvgWindSpeed, windSpeedThreshold,
		)
	}

	return recommendation, nil
}

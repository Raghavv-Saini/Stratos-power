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

// GenerateRecommendation evaluates solar and wind viability based on yearly energy output
// Solar is viable when annual output > 1500 kWh/year (enough to offset typical household usage)
// Wind is viable when annual output > 1000 kWh/year
func (s *RecommendationService) GenerateRecommendation(ctx context.Context, solar models.SolarEstimate, wind models.WindEstimate) (*models.Recommendation, error) {
	// Define viability thresholds based on annual energy output
	const (
		solarAnnualThreshold = 1500.0 // kWh/year - minimum viable solar output
		windAnnualThreshold  = 1000.0 // kWh/year - minimum viable wind output
	)

	// Calculate annual output (monthly * 12)
	solarAnnual := solar.MonthlyOutput * 12
	windAnnual := wind.MonthlyOutput * 12

	// Evaluate viability based on annual output
	solarViable := solarAnnual > solarAnnualThreshold
	windViable := windAnnual > windAnnualThreshold

	// Generate recommendation based on viability
	recommendation := &models.Recommendation{}

	switch {
	case solarViable && windViable:
		recommendation.Type = "hybrid"
		recommendation.Reasoning = fmt.Sprintf(
			"Both solar and wind resources are viable at this location. "+
				"Solar annual output (%.0f kWh/year) exceeds the threshold of %.0f kWh/year, "+
				"and wind annual output (%.0f kWh/year) exceeds the threshold of %.0f kWh/year. "+
				"A hybrid system combining both technologies is recommended for maximum energy production and reliability.",
			solarAnnual, solarAnnualThreshold, windAnnual, windAnnualThreshold,
		)

	case solarViable && !windViable:
		recommendation.Type = "solar"
		recommendation.Reasoning = fmt.Sprintf(
			"Solar energy is the recommended option for this location. "+
				"Solar annual output (%.0f kWh/year) exceeds the threshold of %.0f kWh/year, "+
				"while wind annual output (%.0f kWh/year) is below the threshold of %.0f kWh/year. "+
				"A solar-only installation would be most cost-effective.",
			solarAnnual, solarAnnualThreshold, windAnnual, windAnnualThreshold,
		)

	case !solarViable && windViable:
		recommendation.Type = "wind"
		recommendation.Reasoning = fmt.Sprintf(
			"Wind energy is the recommended option for this location. "+
				"Wind annual output (%.0f kWh/year) exceeds the threshold of %.0f kWh/year, "+
				"while solar annual output (%.0f kWh/year) is below the threshold of %.0f kWh/year. "+
				"A wind-only installation would be most cost-effective.",
			windAnnual, windAnnualThreshold, solarAnnual, solarAnnualThreshold,
		)

	default: // neither viable
		recommendation.Type = "none"
		recommendation.Reasoning = fmt.Sprintf(
			"Renewable energy installation is not recommended for this location. "+
				"Solar annual output (%.0f kWh/year) is below the threshold of %.0f kWh/year, "+
				"and wind annual output (%.0f kWh/year) is below the threshold of %.0f kWh/year. "+
				"The energy output would likely not justify the installation costs.",
			solarAnnual, solarAnnualThreshold, windAnnual, windAnnualThreshold,
		)
	}

	return recommendation, nil
}

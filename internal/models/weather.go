package models

// WeatherData represents current weather conditions at a location
type WeatherData struct {
	CloudCover       float64 `json:"cloud_cover"`        // percentage (0-100)
	CurrentWindSpeed float64 `json:"current_wind_speed"` // m/s
	Temperature      float64 `json:"temperature"`        // celsius
}

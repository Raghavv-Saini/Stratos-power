package models

// Coordinates represents a geographic location with latitude and longitude
type Coordinates struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// Location represents a named geographic location
type Location struct {
	Coordinates
	Name string `json:"name"`
}

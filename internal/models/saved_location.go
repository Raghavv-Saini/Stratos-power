package models

import "time"

// SavedLocation represents a location saved by a user with its energy data
type SavedLocation struct {
	ID         string         `json:"id" db:"id"`
	Name       string         `json:"name" db:"name"`
	Latitude   float64        `json:"latitude" db:"latitude"`
	Longitude  float64        `json:"longitude" db:"longitude"`
	EnergyData EnergyEstimate `json:"energy_data" db:"energy_data"`
	CreatedAt  time.Time      `json:"created_at" db:"created_at"`
}

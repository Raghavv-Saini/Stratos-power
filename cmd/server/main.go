package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"stratos-power-backend/backend/controllers"
	"stratos-power-backend/backend/routes"
	"stratos-power-backend/backend/services"

	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load("backend/.env"); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Get port from environment or use default
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	// Initialize services
	log.Println("Initializing services...")

	// External data services
	weatherService := services.NewWeatherService()
	solarDataService := services.NewSolarDataService()
	windDataService := services.NewWindDataService()

	// Core calculation services
	solarService := services.NewSolarService(solarDataService, weatherService)
	windService := services.NewWindService(windDataService, weatherService)
	forecastService := services.NewForecastService(solarService, windService)
	roiService := services.NewROIService()
	recommendationService := services.NewRecommendationService()

	// Geocoding service
	googleMapsAPIKey := os.Getenv("GOOGLE_MAPS_API_KEY")
	if googleMapsAPIKey == "" {
		log.Println("Warning: GOOGLE_MAPS_API_KEY not set, geocoding features may not work")
	}
	geocodingService := services.NewGeocodingService(googleMapsAPIKey, 24*time.Hour)

	// Initialize controllers
	log.Println("Initializing controllers...")
	energyController := controllers.NewEnergyController(
		solarService,
		windService,
		forecastService,
		recommendationService,
		geocodingService,
	)
	roiController := controllers.NewROIController(roiService)

	// Setup routes
	log.Println("Setting up routes...")
	router := routes.SetupRoutes(energyController, roiController)

	// Start server
	addr := fmt.Sprintf(":%s", port)
	log.Printf("Starting Stratos Power API server on %s", addr)
	log.Printf("Health check available at http://localhost%s/health", addr)
	log.Printf("Energy endpoint available at http://localhost%s/api/energy", addr)
	log.Printf("ROI endpoint available at http://localhost%s/api/roi", addr)

	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

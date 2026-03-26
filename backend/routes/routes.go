package routes

import (
	"net/http"

	"stratos-power-backend/backend/controllers"

	"github.com/gorilla/mux"
)

// SetupRoutes configures all API routes and middleware
func SetupRoutes(
	energyController *controllers.EnergyController,
	roiController *controllers.ROIController,
) *mux.Router {
	router := mux.NewRouter()

	// Apply CORS middleware to all routes
	router.Use(corsMiddleware)

	// API routes
	api := router.PathPrefix("/api").Subrouter()

	// Energy estimation endpoint
	api.HandleFunc("/energy", energyController.HandleGetEnergy).Methods("GET", "OPTIONS")

	// ROI calculation endpoint
	api.HandleFunc("/roi", roiController.HandleCalculateROI).Methods("POST", "OPTIONS")

	// Health check endpoint (outside /api prefix)
	router.HandleFunc("/health", healthCheckHandler).Methods("GET")

	return router
}

// corsMiddleware adds CORS headers to allow frontend communication
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Allow requests from frontend (adjust origin as needed for production)
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Max-Age", "3600")

		// Handle preflight OPTIONS requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		// Continue to next handler
		next.ServeHTTP(w, r)
	})
}

// healthCheckHandler returns the health status of the API
func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}

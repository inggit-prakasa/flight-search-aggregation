package main

import (
	"log"
	"os"

	"flight-search-aggregation/internal/adapters/handlers"
	"flight-search-aggregation/internal/adapters/providers"
	"flight-search-aggregation/internal/core/ports"
	"flight-search-aggregation/internal/core/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// Get data path from env or default
	dataPath := os.Getenv("DATA_PATH")
	if dataPath == "" {
		dataPath = "data"
	}

	// Start Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Initialize Providers
	garuda := providers.NewGarudaProvider(dataPath)
	lion := providers.NewLionProvider(dataPath)
	batik := providers.NewBatikProvider(dataPath)
	airAsia := providers.NewAirAsiaProvider(dataPath)

	allProviders := []ports.FlightProvider{garuda, airAsia, batik, lion}

	// Initialize Service
	svc := services.NewFlightService(allProviders)

	// Initialize Handler
	h := handlers.NewFlightHandler(svc)

	router := gin.Default()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	router.POST("/api/v1/search", h.Search)

	log.Printf("Server starting on port %s...", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

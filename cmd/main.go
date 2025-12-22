package main

import (
	"log"
	"log/slog"
	"os"

	"flight-search-aggregation/internal/adapters/handlers"
	"flight-search-aggregation/internal/adapters/providers"
	"flight-search-aggregation/internal/adapters/repositories"
	"flight-search-aggregation/internal/core/ports"
	"flight-search-aggregation/internal/core/services"

	"github.com/gin-gonic/gin"
)

func main() {
	dataPath := os.Getenv("DATA_PATH")
	if dataPath == "" {
		dataPath = "data"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Initialize Logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	// Initialize Providers
	garuda := providers.NewGarudaProvider(dataPath)
	lion := providers.NewLionProvider(dataPath)
	batik := providers.NewBatikProvider(dataPath)
	airAsia := providers.NewAirAsiaProvider(dataPath)

	allProviders := []ports.FlightProvider{garuda, airAsia, batik, lion}

	// Initialize Service
	flightService := services.NewFlightService(allProviders)

	// Initialize Cache
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}
	cache := repositories.NewRedisCacheRepository(redisAddr)

	// Initialize Cached Service
	cachedFlightService := services.NewCachedFlightService(flightService, cache)

	// Initialize Handler
	h := handlers.NewFlightHandler(cachedFlightService)

	router := gin.Default()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	router.POST("/api/v1/search", h.Search)

	log.Printf("Server starting on port %s...", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

package services

import (
	"context"
	"encoding/json"
	"flight-search-aggregation/internal/core/domain"
	"flight-search-aggregation/internal/core/ports"
	"fmt"
	"time"
)

type CachedFlightService struct {
	next  ports.FlightService
	cache ports.CacheRepository
}

func NewCachedFlightService(flightService ports.FlightService, cache ports.CacheRepository) ports.FlightService {
	return &CachedFlightService{
		next:  flightService,
		cache: cache,
	}
}

func (s *CachedFlightService) SearchFlights(ctx context.Context, req domain.SearchRequest) (domain.SearchResponse, error) {
	cacheKey := generateKey(req)
	if cachedData, err := s.cache.Get(ctx, cacheKey); err == nil {
		cachedData.Metadata.CacheHit = true
		return cachedData, nil
	}

	response, err := s.next.SearchFlights(ctx, req)
	if err != nil {
		response.Metadata.CacheHit = false
		return response, err
	}

	go s.cache.Set(ctx, cacheKey, response, 10*time.Minute)

	return response, nil
}

func generateKey(req domain.SearchRequest) string {
	key := fmt.Sprintf("search:%s:%s:%s:%s:%d",
		req.Origin,
		req.Destination,
		req.DepartureDate,
		req.CabinClass,
		req.Passengers,
	)

	if req.ReturnDate != nil {
		key += fmt.Sprintf(":%s", *req.ReturnDate)
	}

	if req.SortBy != "" {
		key += fmt.Sprintf(":%s:%s", req.SortBy, req.SortOrder)
	}

	// Include filters in cache key
	filterBytes, err := json.Marshal(req.Filters)
	if err == nil {
		if string(filterBytes) != "{}" {
			key += fmt.Sprintf(":%s", string(filterBytes))
		}
	}

	return key
}

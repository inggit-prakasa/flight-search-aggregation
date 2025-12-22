package ports

import (
	"context"

	"flight-search-aggregation/internal/core/domain"
	"time"
)

type FlightProvider interface {
	Search(ctx context.Context, req domain.SearchRequest) ([]domain.Flight, error)
}

type FlightService interface {
	SearchFlights(ctx context.Context, req domain.SearchRequest) (domain.SearchResponse, error)
}

type CacheRepository interface {
	Get(ctx context.Context, key string) (domain.SearchResponse, error)
	Set(ctx context.Context, key string, value domain.SearchResponse, ttl time.Duration) error
}

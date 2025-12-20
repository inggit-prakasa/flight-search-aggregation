package ports

import (
	"context"

	"flight-search-aggregation/internal/core/domain"
)

type FlightProvider interface {
	Search(ctx context.Context, req domain.SearchRequest) ([]domain.Flight, error)
}

type FlightService interface {
	SearchFlights(ctx context.Context, req domain.SearchRequest) (domain.SearchResponse, error)
}

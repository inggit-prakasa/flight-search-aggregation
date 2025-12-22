package services

import (
	"context"
	"log/slog"
	"sort"
	"sync"
	"time"

	"flight-search-aggregation/internal/core/domain"
	"flight-search-aggregation/internal/core/ports"
)

type flightService struct {
	providers []ports.FlightProvider
}

func NewFlightService(providers []ports.FlightProvider) ports.FlightService {
	return &flightService{
		providers: providers,
	}
}

func (s *flightService) SearchFlights(ctx context.Context, req domain.SearchRequest) (domain.SearchResponse, error) {
	start := time.Now()

	var (
		wg             sync.WaitGroup
		mu             sync.Mutex
		allFlights     []domain.Flight
		successCounter int
		failedCounter  int
	)

	for _, p := range s.providers {
		wg.Add(1)

		go func(provider ports.FlightProvider) {
			defer wg.Done()

			// HIT API provider
			flights, err := provider.Search(ctx, req)

			// Lock mutex to update shared data
			mu.Lock()
			defer mu.Unlock()

			if err != nil {
				slog.ErrorContext(ctx, "Provider search failed", "error", err.Error())
				failedCounter++
				return
			}

			// Append flights to the shared slice
			successCounter++
			allFlights = append(allFlights, flights...)
		}(p)
	}

	// Wait for all goroutines to complete
	wg.Wait()

	// Filter flights based on search criteria
	filteredFlights := s.filterFlights(allFlights, req.Filters)

	// Calculate scores for each flight
	s.calculateScores(filteredFlights)

	// Sort flights based on the specified criteria
	s.sortFlights(filteredFlights, req.SortBy, req.SortOrder)

	elapsed := time.Since(start)

	// Return response
	return domain.SearchResponse{
		Results: filteredFlights,
		Metadata: domain.Metadata{
			TotalResults:       len(filteredFlights),
			ProvidersQueried:   len(s.providers),
			ProvidersSucceeded: successCounter,
			ProvidersFailed:    failedCounter,
			SearchTimeMs:       elapsed.Milliseconds(),
		},
		SearchCriteria: domain.SearchCriteria{
			Origin:        req.Origin,
			Destination:   req.Destination,
			DepartureDate: req.DepartureDate,
			Passengers:    req.Passengers,
			CabinClass:    req.CabinClass,
		},
	}, nil
}

func (s *flightService) filterFlights(flights []domain.Flight, filters domain.Filters) []domain.Flight {
	var filtered []domain.Flight
	for _, f := range flights {
		// Filter by price range
		if filters.MinPrice != nil && f.Price.Amount < int(*filters.MinPrice) {
			continue
		}

		if filters.MaxPrice != nil && f.Price.Amount > int(*filters.MaxPrice) {
			continue
		}

		// Filter by max stops
		if filters.MaxStops != nil && f.Stops > *filters.MaxStops {
			continue
		}

		// Filter by max duration
		if filters.MaxDuration != nil && f.Duration.TotalMinutes > int(*filters.MaxDuration) {
			continue
		}

		if len(filters.Airlines) > 0 {
			found := false
			for _, a := range filters.Airlines {
				if f.Airline.Name == a {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		filtered = append(filtered, f)
	}
	return filtered
}

func (s *flightService) calculateScores(flights []domain.Flight) {
	// Calculate best value using a generalized cost model
	// Score = Price + (TotalDuration * TimeValue)
	// Assumption : Time value is approximately 1000 IDR per minute
	// A lower score indicates better value (cheaper price or shorter duration)
	const timeValuePerMinute = 1000.0 // IDR per minute

	for i := range flights {
		flights[i].Score = float64(flights[i].Price.Amount) + (float64(flights[i].Duration.TotalMinutes) * timeValuePerMinute)
	}
}

func (s *flightService) sortFlights(flights []domain.Flight, sortBy, sortOrder string) {
	sort.Slice(flights, func(i, j int) bool {
		less := false
		switch sortBy {
		case "price":
			less = flights[i].Price.Amount < flights[j].Price.Amount
		case "duration":
			less = flights[i].Duration.TotalMinutes < flights[j].Duration.TotalMinutes
		case "departure":
			less = flights[i].Departure.Datetime.Before(flights[j].Departure.Datetime)
		case "arrival":
			less = flights[i].Arrival.Datetime.Before(flights[j].Arrival.Datetime)
		default:
			// Default to best value score
			less = flights[i].Score < flights[j].Score
		}

		if sortOrder == "desc" {
			return !less
		}
		return less
	})
}

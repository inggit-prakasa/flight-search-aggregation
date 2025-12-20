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

	var wg sync.WaitGroup
	resultsCh := make(chan []domain.Flight, len(s.providers))
	errCh := make(chan error, len(s.providers))
	countErr := make(chan int, len(s.providers))
	countSuccess := make(chan int, len(s.providers))

	// 1. Aggregate from providers in parallel
	for _, p := range s.providers {
		wg.Add(1)
		go func(provider ports.FlightProvider) {
			defer wg.Done()
			flights, err := provider.Search(ctx, req)
			if err != nil {
				slog.Error("Provider search failed", "error", err.Error())
				errCh <- err
				countErr <- 1
				return
			}
			countSuccess <- 1
			resultsCh <- flights
		}(p)
	}

	wg.Wait()
	close(resultsCh)
	close(errCh)
	close(countErr)
	close(countSuccess)

	var allFlights []domain.Flight
	for flights := range resultsCh {
		allFlights = append(allFlights, flights...)
	}

	var countFailed int
	for err := range countErr {
		countFailed += err
	}

	var countSuccessTotal int
	for success := range countSuccess {
		countSuccessTotal += success
	}

	// 2. Filter
	filteredFlights := s.filterFlights(allFlights, req.Filters)

	// 3. Score/Rank
	s.calculateScores(filteredFlights)

	// 4. Sort
	s.sortFlights(filteredFlights, req.SortBy, req.SortOrder)

	elapsed := time.Since(start)

	return domain.SearchResponse{
		Results: filteredFlights,
		Metadata: domain.Metadata{
			TotalResults:       len(filteredFlights),
			ProvidersQueried:   len(s.providers),
			ProvidersSucceeded: countSuccessTotal,
			ProvidersFailed:    countFailed,
			SearchTimeMs:       elapsed.Milliseconds(),
			CacheHit:           false,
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
		if filters.MinPrice != nil && f.Price.Amount < int(*filters.MinPrice) {
			continue
		}

		if filters.MaxPrice != nil && f.Price.Amount > int(*filters.MaxPrice) {
			continue
		}

		if filters.MaxStops != nil && f.Stops > *filters.MaxStops {
			continue
		}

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
	// Simple scoring: Lower is better? Or Higher is better?
	// Let's say Score is a "value index" where higher is better.
	// But usually "Rank" implies sorting.
	// Let's implement a simple cost function: Cost = Price + (Duration * CostPerMinute)
	// Let's assume user values time at 1000 IDR per minute (~60k/hour)
	const timeValuePerMinute = 1000.0

	for i := range flights {
		// Score = Price + TimeValue. Lower score is better rank.
		// To map to "Best Value" where higher might be displayed as better, we can invert or just use this "Cost" for sorting.
		// Let's store the "Cost" in Score for now.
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
			// Default to "best value" (Score)
			less = flights[i].Score < flights[j].Score
		}

		if sortOrder == "desc" {
			return !less
		}
		return less
	})
}

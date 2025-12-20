package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"

	"flight-search-aggregation/internal/core/domain"
)

type GarudaProvider struct {
	dataPath string
}

func NewGarudaProvider(dataPath string) *GarudaProvider {
	return &GarudaProvider{
		dataPath: dataPath,
	}
}

type GarudaFlight struct {
	FlightID        string               `json:"flight_id"`
	Airline         string               `json:"airline"`
	AirlineCode     string               `json:"airline_code"`
	Departure       GarudaFlightEndpoint `json:"departure"`
	Arrival         GarudaFlightEndpoint `json:"arrival"`
	DurationMinutes int                  `json:"duration_minutes"`
	Stops           int                  `json:"stops"`
	Aircraft        string               `json:"aircraft"`
	Price           GarudaTypes          `json:"price"`
	AvailableSeats  int                  `json:"available_seats"`
	FareClass       string               `json:"fare_class"`
	Baggage         GarudaBaggage        `json:"baggage"`
	Amenities       []string             `json:"amenities"`
}

type GarudaBaggage struct {
	CarryOn int `json:"carry_on"`
	Checked int `json:"checked"`
}

type GarudaTypes struct {
	Amount   int    `json:"amount"`
	Currency string `json:"currency"`
}

type GarudaFlightEndpoint struct {
	Airport  string    `json:"airport"`
	City     string    `json:"city"`
	Time     time.Time `json:"time"` // 2025-12-15T08:50:00+08:00
	Terminal string    `json:"terminal"`
}

type garudaResponse struct {
	Status  string         `json:"status"`
	Flights []GarudaFlight `json:"flights"`
}

func (p *GarudaProvider) Search(ctx context.Context, req domain.SearchRequest) ([]domain.Flight, error) {
	slog.InfoContext(ctx, "Searching Garuda flights", "origin", req.Origin, "destination", req.Destination, "departureDate", req.DepartureDate)

	delay := time.Duration(50+rand.Intn(51)) * time.Millisecond
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(delay):
	}

	// Read Mock Data
	data, err := os.ReadFile(filepath.Join(p.dataPath, "garuda_indonesia_search_response.json"))
	if err != nil {
		return nil, fmt.Errorf("failed to read mock data: %w", err)
	}

	var resp garudaResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse mock data: %w", err)
	}

	var flights []domain.Flight
	for _, f := range resp.Flights {
		// Filter by origin/dest/date if needed, but for mock we might just return all if they match roughly or ignore.
		// Let's at least filter by origin/dest to be realistic if the mock data has multiple.
		if f.Departure.Airport != req.Origin || f.Arrival.Airport != req.Destination {
			continue
		}
		// Also date check (simplified string check)
		// Mock date format: "2025-12-15 10:00:00"
		if len(f.Departure.Time.Format("2006-01-02")) >= 10 && f.Departure.Time.Format("2006-01-02") != req.DepartureDate {
			continue
		}

		if f.FareClass != req.CabinClass {
			continue
		}

		// Convert duration to int
		duration := int(f.Arrival.Time.Sub(f.Departure.Time).Minutes())

		flights = append(flights, domain.Flight{
			ID: fmt.Sprintf("%s_%s", f.FlightID, strings.ReplaceAll(f.Airline, " ", "")),
			Airline: domain.Airline{
				Name: f.Airline,
				Code: f.AirlineCode,
			},
			Provider:     f.Airline,
			FlightNumber: f.FlightID,
			Departure: domain.FlightEndpoint{
				Airport:   f.Departure.Airport,
				City:      f.Departure.City,
				Datetime:  f.Departure.Time,
				Timestamp: int(f.Departure.Time.Unix()),
			},
			Arrival: domain.FlightEndpoint{
				Airport:   f.Arrival.Airport,
				City:      f.Arrival.City,
				Datetime:  f.Arrival.Time,
				Timestamp: int(f.Arrival.Time.Unix()),
			},
			Duration: domain.Duration{
				TotalMinutes: duration,
				Formatted:    fmt.Sprintf("%dh %dm", duration/60, duration%60),
			},
			Stops: f.Stops,
			Price: domain.Price{
				Amount:   f.Price.Amount,
				Currency: f.Price.Currency,
			},
			AvailableSeats: f.AvailableSeats,
			CabinClass:     f.FareClass,
			Aircraft:       f.Aircraft,
			Amenities:      f.Amenities,
			Baggage: domain.Baggage{
				CarryOn: fmt.Sprintf("%d", f.Baggage.CarryOn),
				Checked: fmt.Sprintf("%d", f.Baggage.Checked),
			},
		})
	}

	return flights, nil
}

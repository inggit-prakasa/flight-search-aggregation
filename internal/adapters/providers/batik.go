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

type BatikProvider struct {
	dataPath string
}

func NewBatikProvider(dataPath string) *BatikProvider {
	return &BatikProvider{dataPath: dataPath}
}

type batikResponse struct {
	Code    int      `json:"code"`
	Message string   `json:"message"`
	Results []Result `json:"results"`
}

type Result struct {
	FlightNumber      string       `json:"flightNumber"`
	AirlineName       string       `json:"airlineName"`
	AirlineIATA       string       `json:"airlineIATA"`
	Origin            string       `json:"origin"`
	Destination       string       `json:"destination"`
	DepartureDateTime string       `json:"departureDateTime"`
	ArrivalDateTime   string       `json:"arrivalDateTime"`
	TravelTime        string       `json:"travelTime"`
	NumberOfStops     int          `json:"numberOfStops"`
	Fare              Fare         `json:"fare"`
	SeatsAvailable    int          `json:"seatsAvailable"`
	AircraftModel     string       `json:"aircraftModel"`
	BaggageInfo       string       `json:"baggageInfo"`
	OnboardServices   []string     `json:"onboardServices"`
	Connections       []Connection `json:"connections"`
}

type Fare struct {
	BasePrice    int    `json:"basePrice"`
	Taxes        int    `json:"taxes"`
	TotalPrice   int    `json:"totalPrice"`
	CurrencyCode string `json:"currencyCode"`
	Class        string `json:"class"`
}

type Connection struct {
	StopAirport  string `json:"stopAirport"`
	StopDuration string `json:"stopDuration"`
}

func (p *BatikProvider) Search(ctx context.Context, req domain.SearchRequest) ([]domain.Flight, error) {
	slog.Info("Searching flights from Batik provider", "origin", req.Origin, "destination", req.Destination, "departureDate", req.DepartureDate, "cabinClass", req.CabinClass)
	delay := time.Duration(200+rand.Intn(201)) * time.Millisecond
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(delay):
	}

	const (
		layout = "2006-01-02T15:04:05-0700"
	)

	fareClass := map[string]string{
		"Y": "economy",
	}

	data, err := os.ReadFile(filepath.Join(p.dataPath, "batik_air_search_response.json"))
	if err != nil {
		slog.Error("Failed to read mock data", "error", err.Error())
		return nil, fmt.Errorf("failed to read mock data: %w", err)
	}

	var resp batikResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		slog.Error("Failed to parse mock data", "error", err.Error())
		return nil, fmt.Errorf("failed to parse mock data: %w", err)
	}

	cityMap := map[string]string{
		"CGK": "Jakarta",
		"DPS": "Denpasar",
	}

	var flights []domain.Flight
	for _, f := range resp.Results {
		if f.Origin != req.Origin || f.Destination != req.Destination {
			slog.Info("Flight does not match origin or destination", "origin", f.Origin, "destination", f.Destination, "expectedOrigin", req.Origin, "expectedDestination", req.Destination)
			continue
		}

		// TODO :: Add cabin class filter
		if fareClass[f.Fare.Class] != req.CabinClass {
			slog.Info("Flight does not match cabin class", "cabinClass", f.Fare.Class, "expectedCabinClass", req.CabinClass)
			continue
		}

		depTime, err := time.Parse(layout, f.DepartureDateTime)
		if err != nil {
			slog.Error("Failed to parse departure datetime", "error", err.Error())
			continue
		}

		// 2. Parse Arrival
		arrTime, err := time.Parse(layout, f.ArrivalDateTime)
		if err != nil {
			slog.Error("Failed to parse arrival datetime", "error", err.Error())
			continue
		}

		// 3. Calculate Duration
		duration := int(arrTime.Sub(depTime).Minutes())

		// Split Baggage
		baggageParts := strings.Split(f.BaggageInfo, ", ")
		cabinBaggage := baggageParts[0]
		checkedBaggage := baggageParts[1]

		flights = append(flights, domain.Flight{
			ID:           fmt.Sprintf("%s_%s", f.FlightNumber, strings.ReplaceAll(f.AirlineName, " ", "")),
			FlightNumber: f.FlightNumber,
			Duration: domain.Duration{
				TotalMinutes: duration,
				Formatted:    fmt.Sprintf("%dh %dm", duration/60, duration%60),
			},
			Price:      domain.Price{Amount: int(f.Fare.TotalPrice), Currency: f.Fare.CurrencyCode},
			Stops:      f.NumberOfStops,
			CabinClass: fareClass[f.Fare.Class],
			Provider:   f.AirlineName,
			Airline: domain.Airline{
				Name: f.AirlineName,
				Code: f.AirlineIATA,
			},
			Departure: domain.FlightEndpoint{
				Airport:   f.Origin,
				City:      cityMap[f.Origin],
				Timestamp: int(depTime.Unix()),
				Datetime:  depTime,
			},
			Arrival: domain.FlightEndpoint{
				Airport:   f.Destination,
				City:      cityMap[f.Destination],
				Timestamp: int(arrTime.Unix()),
				Datetime:  arrTime,
			},
			AvailableSeats: f.SeatsAvailable,
			Aircraft:       f.AircraftModel,
			Amenities:      f.OnboardServices,
			Baggage: domain.Baggage{
				CarryOn: cabinBaggage,
				Checked: checkedBaggage,
			},
			Score: 0,
		})
	}

	return flights, nil
}

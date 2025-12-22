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

type LionProvider struct {
	dataPath string
}

func NewLionProvider(dataPath string) *LionProvider {
	return &LionProvider{dataPath: dataPath}
}

type Carrier struct {
	Name string `json:"name"`
	Iata string `json:"iata"`
}

type Endpoint struct {
	Code string `json:"code"`
	Name string `json:"name"`
	City string `json:"city"`
}

type Route struct {
	From Endpoint `json:"from"`
	To   Endpoint `json:"to"`
}

type Schedule struct {
	Departure         string `json:"departure"`
	DepartureTimezone string `json:"departure_timezone"`
	Arrival           string `json:"arrival"`
	ArrivalTimezone   string `json:"arrival_timezone"`
}

type Pricing struct {
	Total    int    `json:"total"`
	Currency string `json:"currency"`
	FareType string `json:"fare_type"`
}

type BaggageAllowance struct {
	Cabin string `json:"cabin"`
	Hold  string `json:"hold"`
}

type Services struct {
	WifiAvailable    bool             `json:"wifi_available"`
	MealsIncluded    bool             `json:"meals_included"`
	BaggageAllowance BaggageAllowance `json:"baggage_allowance"`
}

type Data struct {
	AvailableFlights []AvailableFlight `json:"available_flights"`
}

type Layover struct {
	Airport         string `json:"airport"`
	DurationMinutes int    `json:"duration_minutes"`
}

type AvailableFlight struct {
	ID         string    `json:"id"`
	Carrier    Carrier   `json:"carrier"`
	Route      Route     `json:"route"`
	Schedule   Schedule  `json:"schedule"`
	FlightTime int       `json:"flight_time"`
	IsDirect   bool      `json:"is_direct"`
	Pricing    Pricing   `json:"pricing"`
	SeatsLeft  int       `json:"seats_left"`
	PlaneType  string    `json:"plane_type"`
	Services   Services  `json:"services"`
	StopCount  int       `json:"stop_count"`
	Layovers   []Layover `json:"layovers"`
}

type lionResponse struct {
	Success bool `json:"success"`
	Data    Data `json:"data"`
}

func (p *LionProvider) Search(ctx context.Context, req domain.SearchRequest) ([]domain.Flight, error) {
	slog.Info("Searching flights from Lion Air", "origin", req.Origin, "destination", req.Destination, "departureDate", req.DepartureDate)

	delay := time.Duration(100+rand.Intn(101)) * time.Millisecond
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(delay):
	}

	data, err := os.ReadFile(filepath.Join(p.dataPath, "lion_air_search_response.json"))
	if err != nil {
		return nil, fmt.Errorf("failed to read mock data: %w", err)
	}

	var resp lionResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse mock data: %w", err)
	}

	var flights []domain.Flight
	for _, f := range resp.Data.AvailableFlights {
		if f.Route.From.Code != req.Origin || f.Route.To.Code != req.Destination {
			slog.Info("Flight does not match origin or destination", "origin", req.Origin, "destination", req.Destination, "flightOrigin", f.Route.From.Code, "flightDestination", f.Route.To.Code)
			continue
		}

		// Date check
		if len(f.Schedule.Departure) >= 10 && f.Schedule.Departure[:10] != req.DepartureDate {
			slog.Info("Flight does not match departure date", "departureDate", req.DepartureDate, "flightDepartureDate", f.Schedule.Departure[:10])
			continue
		}

		// Cabin class check
		if !strings.EqualFold(f.Pricing.FareType, req.CabinClass) {
			slog.Info("Flight does not match cabin class (case insensitive)", "cabinClass", req.CabinClass, "flightCabinClass", f.Pricing.FareType)
			continue
		}

		// Add Amenities
		amenities := []string{}
		if f.Services.WifiAvailable {
			amenities = append(amenities, "Wifi")
		}
		if f.Services.MealsIncluded {
			amenities = append(amenities, "Meals")
		}

		layout := "2006-01-02T15:04:05"

		// Load Location & Parse Departure
		locDep, err := time.LoadLocation(f.Schedule.DepartureTimezone)
		if err != nil {
			locDep = time.UTC
		}
		tDep, _ := time.ParseInLocation(layout, f.Schedule.Departure, locDep)

		// Load Location & Parse Arrival
		locArr, err := time.LoadLocation(f.Schedule.ArrivalTimezone)
		if err != nil {
			locArr = time.UTC
		}
		tArr, _ := time.ParseInLocation(layout, f.Schedule.Arrival, locArr)

		// Calculate Duration
		duration := tArr.Sub(tDep).Minutes()

		flights = append(flights, domain.Flight{
			ID:       fmt.Sprintf("%s_%s", f.ID, strings.ReplaceAll(f.Carrier.Name, " ", "")),
			Provider: f.Carrier.Name,
			Airline: domain.Airline{
				Name: f.Carrier.Name,
				Code: f.Carrier.Iata},
			FlightNumber: f.ID,
			Departure: domain.FlightEndpoint{
				Airport:   f.Route.From.Code,
				City:      f.Route.From.City,
				Datetime:  tDep,
				Timestamp: int(tDep.Unix()),
			},
			Arrival: domain.FlightEndpoint{
				Airport:   f.Route.To.Code,
				City:      f.Route.To.City,
				Datetime:  tArr,
				Timestamp: int(tArr.Unix()),
			},
			Duration: domain.Duration{
				TotalMinutes: int(duration),
				Formatted:    fmt.Sprintf("%dh %dm", int(duration/60), int(duration)%60),
			},
			Stops: len(f.Layovers),
			Price: domain.Price{
				Amount:   int(f.Pricing.Total),
				Currency: f.Pricing.Currency},
			AvailableSeats: f.SeatsLeft,
			CabinClass:     strings.ToLower(f.Pricing.FareType),
			Aircraft:       f.PlaneType,
			Amenities:      amenities,
			Baggage: domain.Baggage{
				CarryOn: f.Services.BaggageAllowance.Cabin,
				Checked: f.Services.BaggageAllowance.Hold},
		})
	}

	return flights, nil
}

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

type AirAsiaProvider struct {
	dataPath string
}

func NewAirAsiaProvider(dataPath string) *AirAsiaProvider {
	return &AirAsiaProvider{dataPath: dataPath}
}

type airAsiaResponse struct {
	Status  string          `json:"status"`
	Flights []airAsiaFlight `json:"flights"`
}

type airAsiaFlight struct {
	FlightCode    string        `json:"flight_code"`
	Airline       string        `json:"airline"`
	FromAirport   string        `json:"from_airport"`
	ToAirport     string        `json:"to_airport"`
	DepartTime    time.Time     `json:"depart_time"`
	ArriveTime    time.Time     `json:"arrive_time"`
	DurationHours float64       `json:"duration_hours"`
	DirectFlight  bool          `json:"direct_flight"`
	PriceIdr      int           `json:"price_idr"`
	Seats         int           `json:"seats"`
	CabinClass    string        `json:"cabin_class"`
	BaggageNote   string        `json:"baggage_note"`
	Stops         []interface{} `json:"stops"`
}

func (p *AirAsiaProvider) Search(ctx context.Context, req domain.SearchRequest) ([]domain.Flight, error) {

	slog.Info("Searching AirAsia flights", "origin", req.Origin, "destination", req.Destination, "departureDate", req.DepartureDate, "cabinClass", req.CabinClass)
	// Simulate failure (10%)
	if rand.Float32() < 0.1 {
		slog.Error("AirAsia provider unavailable")
		return nil, fmt.Errorf("provider unavailable")
	}

	delay := time.Duration(50+rand.Intn(101)) * time.Millisecond
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(delay):
	}

	data, err := os.ReadFile(filepath.Join(p.dataPath, "airasia_search_response.json"))
	if err != nil {
		slog.Error("Failed to read mock data", "error", err)
		return nil, fmt.Errorf("failed to read mock data: %w", err)
	}

	var resp airAsiaResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		slog.Error("Failed to parse mock data", "error", err)
		return nil, fmt.Errorf("failed to parse mock data: %w", err)
	}

	var flights []domain.Flight
	for _, f := range resp.Flights {
		if f.FromAirport != req.Origin || f.ToAirport != req.Destination {
			continue
		}
		if len(f.DepartTime.Format("2006-01-02")) >= 10 && f.DepartTime.Format("2006-01-02") != req.DepartureDate {
			continue
		}

		if f.CabinClass != req.CabinClass {
			continue
		}

		duration := int(f.ArriveTime.Sub(f.DepartTime).Minutes())

		// Airline code is the first 2 characters of the flight code
		airlineCode := ""
		if len(f.FlightCode) >= 2 {
			airlineCode = f.FlightCode[:2]
		}

		// Mapped City from Airport Code
		// TODO :: Must always map the city, if not found, use the airport code or leave it empty
		cityMap := map[string]string{
			"CGK": "Jakarta",
			"DPS": "Denpasar",
		}

		// Baggage note is in the format "carry_on checked bags"
		carry_on := ""
		checked := ""
		if f.BaggageNote != "" {
			splitBaggage := strings.Split(f.BaggageNote, ",")
			carry_on = splitBaggage[0]
			checked = strings.ReplaceAll(splitBaggage[1], " checked bags ", "")
		}

		flights = append(flights, domain.Flight{
			ID:       fmt.Sprintf("%s_%s", f.FlightCode, f.Airline),
			Provider: f.Airline,
			Airline: domain.Airline{
				Name: f.Airline,
				Code: airlineCode,
			},
			FlightNumber: f.FlightCode,
			Departure: domain.FlightEndpoint{
				Airport:   f.FromAirport,
				City:      cityMap[f.FromAirport],
				Timestamp: int(f.DepartTime.Unix()),
				Datetime:  f.DepartTime,
			},
			Arrival: domain.FlightEndpoint{
				Airport:   f.ToAirport,
				City:      cityMap[f.ToAirport],
				Timestamp: int(f.ArriveTime.Unix()),
				Datetime:  f.ArriveTime,
			},
			Duration: domain.Duration{
				TotalMinutes: duration,
				Formatted:    fmt.Sprintf("%dh %dm", duration/60, duration%60),
			},
			Stops:          len(f.Stops),
			Price:          domain.Price{Amount: f.PriceIdr, Currency: "IDR"},
			AvailableSeats: f.Seats,
			CabinClass:     f.CabinClass,
			Aircraft:       "",
			Amenities:      []string{},
			Baggage: domain.Baggage{
				CarryOn: carry_on,
				Checked: checked,
			},
		})
	}

	return flights, nil
}

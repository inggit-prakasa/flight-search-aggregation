package domain

import "time"

type SearchRequest struct {
	Origin        string  `json:"origin" binding:"required"`
	Destination   string  `json:"destination" binding:"required"`
	DepartureDate string  `json:"departureDate" binding:"required"` // YYYY-MM-DD
	ReturnDate    *string `json:"returnDate,omitempty"`
	Passengers    int     `json:"passengers" binding:"required"`
	CabinClass    string  `json:"cabinClass" binding:"required,oneof=economy business"` // economy, business
	Filters       Filters `json:"filters,omitempty"`
	SortBy        string  `json:"sortBy,omitempty"`    // price, duration, departure, arrival
	SortOrder     string  `json:"sortOrder,omitempty"` // asc, desc
}

type Filters struct {
	MinPrice    *float64 `json:"minPrice,omitempty"`
	MaxPrice    *float64 `json:"maxPrice,omitempty"`
	MaxStops    *int     `json:"maxStops,omitempty"`
	Airlines    []string `json:"airlines,omitempty"`
	MaxDuration *int     `json:"maxDuration,omitempty"`
}

type SearchResponse struct {
	SearchCriteria SearchCriteria `json:"search_criteria"`
	Metadata       Metadata       `json:"metadata"`
	Results        []Flight       `json:"results"`
}

type Flight struct {
	ID             string         `json:"id"`
	Provider       string         `json:"provider"`
	Airline        Airline        `json:"airline"`
	FlightNumber   string         `json:"flight_number"`
	Departure      FlightEndpoint `json:"departure"`
	Arrival        FlightEndpoint `json:"arrival"`
	Duration       Duration       `json:"duration"`
	Stops          int            `json:"stops"`
	Price          Price          `json:"price"`
	AvailableSeats int            `json:"available_seats"`
	CabinClass     string         `json:"cabin_class"`
	Aircraft       string         `json:"aircraft"`
	Amenities      []string       `json:"amenities"`
	Baggage        Baggage        `json:"baggage"`
	Score          float64        `json:"-"`
}

type SearchCriteria struct {
	Origin        string `json:"origin"`
	Destination   string `json:"destination"`
	DepartureDate string `json:"departure_date"`
	Passengers    int    `json:"passengers"`
	CabinClass    string `json:"cabin_class"`
}

type Metadata struct {
	TotalResults       int   `json:"total_results"`
	ProvidersQueried   int   `json:"providers_queried"`
	ProvidersSucceeded int   `json:"providers_succeeded"`
	ProvidersFailed    int   `json:"providers_failed"`
	SearchTimeMs       int64 `json:"search_time_ms"`
	CacheHit           bool  `json:"cache_hit"`
}

type Airline struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

type FlightEndpoint struct {
	Airport   string    `json:"airport"`
	City      string    `json:"city"`
	Datetime  time.Time `json:"datetime"`
	Timestamp int       `json:"timestamp"`
}

type Duration struct {
	TotalMinutes int    `json:"total_minutes"`
	Formatted    string `json:"formatted"`
}

type Price struct {
	Amount   int    `json:"amount"`
	Currency string `json:"currency"`
}

type Baggage struct {
	CarryOn string `json:"carry_on"`
	Checked string `json:"checked"`
}

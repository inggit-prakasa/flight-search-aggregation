# Flight Search Aggregation

This is a Flight Search & Aggregation System that combines flight data from multiple airline APIs (mocked), processes and filters results, and returns optimized search results.

## Features

- **Aggregation**: Fetches flight data from multiple providers (Garuda Indonesia, Lion Air, Batik Air, AirAsia) in parallel.
- **Normalization**: Converts different provider response formats into a unified internal model.
- **Search & Filter**: Supports filtering by price, stops, airlines, and duration.
- **Sorting**: Sort by price, duration, departure time, arrival time, or "best value".
- **Resilience**: Handles provider timeouts and failures (e.g., AirAsia's 10% failure rate).
- **Clean Architecture**: Follows separation of concerns with Domain, Ports, Services, and Adapters.

## Project Structure

```
.
├── cmd/
│   └── main.go                 # Application entry point
├── data/                       # Mock data files (JSON)
├── internal/
│   ├── adapters/
│   │   ├── handlers/           # HTTP handlers
│   │   └── providers/          # Flight provider implementations (mock)
│   ├── core/
│   │   ├── domain/             # Domain models
│   │   ├── ports/              # Interfaces (Input/Output ports)
│   │   └── services/           # Business logic
└── README.md
```

## Setup and Usage

### Prerequisites

- Go 1.21 or later

### Running the Application

1. Clone the repository.
2. Run the application:

```bash
go run cmd/main.go
```

The server will start on port 8080.

### API Usage

**Endpoint:** `POST /api/v1/search`

**Request Body:**

```json
{
    "origin": "CGK",
    "destination": "DPS",
    "departureDate": "2025-12-15",
    "filters": {
        "maxPrice": 2000000,
        "airlines": ["Garuda Indonesia", "Lion Air"]
    },
    "sortBy": "price",
    "sortOrder": "asc"
}
```

**Response:**

```json
{
    "results": [
        {
            "id": "JT-JT202",
            "airline": "Lion Air",
            "flightNumber": "JT202",
            "origin": "CGK",
            "destination": "DPS",
            "departureTime": "2025-12-15T08:00:00+07:00",
            "arrivalTime": "2025-12-15T10:50:00+08:00",
            "duration": 110,
            "price": 1000000,
            "currency": "IDR",
            "stops": 0,
            "cabinClass": "economy",
            "score": 1110000
        }
        // ... more results
    ],
    "metadata": {
        "totalResults": 1,
        "searchTime": "152.34ms"
    }
}
```

## Design Choices

- **Architecture**: Used Hexagonal Architecture (Ports and Adapters) to decouple business logic from external providers and transport layers.
- **Concurrency**: `sync.WaitGroup` is used to query all providers in parallel, significantly reducing total response time compared to sequential processing.
- **Error Handling**: Provider errors are logged (or ignored in this case) to ensure the aggregation result is returned even if one provider fails (Partial Availability).
- **Mocking**: Providers simulate network latency and failures to mimic real-world scenarios.

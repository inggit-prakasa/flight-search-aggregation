# Flight Search Aggregation

Project sistem pencarian tiket pesawat. Datanya meangambil dari beberapa API maskapai (mock data).

## How to Run the Project

1. Pastikan udah install **Go** (versi 1.21 ke atas).
2. Clone repo ini.
3. Jalanin perintah ini di terminal:
   ```bash
   go run cmd/main.go
   ```
4. Server bakal jalan di port `8080`.

Note : Pastikan juga sudah ada redis running di port `6379`. Karena project ini menggunakan redis sebagai cache.

## How to run with Docker

1. Pastikan udah install **Docker**.
2. Jalanin perintah ini di terminal:
   ```bash
   docker-compose up --build
   ```
3. Server bakal jalan di port `8080`.

## How to Use the API

Send a POST request to `POST /api/v1/search`.

Body Request:

```json
{
  "origin": "CGK", // required
  "destination": "DPS", // required
  "departureDate": "2025-12-15", // required
  "returnDate": null,
  "passengers": 1, // required
  "cabinClass": "economy", // economy, business : required
  "filters": {
    "minPrice": 500000, // optional
    "maxPrice": 3000000, // optional
    "maxStops": 1, // optional
    "airlines": [
      "Garuda Indonesia",
      "Lion Air"
    ], // optional
    "maxDuration": 300 // optional
  }, // filters :  optional
  "sortBy": "price", // price, duration, stops : optional
  "sortOrder": "asc" // asc, desc : optional
}
```

## Kenapa Bikin Gini (Design Choices)

- **Struktur Kodingan**: saya menggunakan Hexagonal Architecture biar rapi, misahin logic bisnis sama urusan luar kayak HTTP atau database.
- **Concurrency**: Pake `goroutine` sama `waitgroup` biar saat ngambil data dari banyak maskapai bisa barengan, jadi lebih cepet responsenya.
- **Error Handling**: Kalo ada satu maskapai error atau timeout, sistem tetap jalan dan balikin hasil dari maskapai yang lain.
- **Mocking**: Datanya masih dummy json buat simulasi aja.


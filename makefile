run :
	go run cmd/main.go

test :
	go test ./...

build :
	go build -o flight-search-aggregation cmd/main.go

docker-build :
	docker build -t flight-search-aggregation .

docker-compose :
	docker compose up -d --build
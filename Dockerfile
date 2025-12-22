FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o main ./cmd/main.go 

FROM alpine:latest
RUN apk add --no-cache tzdata
WORKDIR /root/
COPY --from=builder /app/main .
COPY --from=builder /app/data ./data
COPY --from=builder /app/.env . 

EXPOSE 8080
CMD ["./main"]
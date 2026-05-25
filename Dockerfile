# Build stage
FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o bin/ripple ./cmd/api

# Run stage — μόνο αντιγράφει το binary, ΔΕΝ κάνει build
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/bin/ripple  .
EXPOSE 3000
CMD ["./ripple"]
FROM golang:1.25 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o sub_service ./cmd/app/main.go

# -- runtime image --
FROM debian:12-slim

WORKDIR /app

COPY --from=builder /app/sub_service .
COPY migrations ./migrations

EXPOSE 8080

CMD ["./sub_service"]

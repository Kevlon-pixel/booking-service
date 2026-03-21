FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY go.mod go.sum* ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /out/room-booking ./cmd/server

FROM alpine:3.21

WORKDIR /app

COPY --from=builder /out/room-booking /usr/local/bin/room-booking

EXPOSE 8080

ENTRYPOINT ["room-booking"]

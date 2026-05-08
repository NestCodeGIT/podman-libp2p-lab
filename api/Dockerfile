FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod ./

RUN go mod download

COPY . .

RUN go build -o api main.go

FROM alpine:latest

COPY --from=builder /app/api /api

ENTRYPOINT ["/api"]
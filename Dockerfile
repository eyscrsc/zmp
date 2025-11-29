# syntax=docker/dockerfile:1

FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY go.sum ./
RUN go mod download

COPY . .

RUN go build -o zmp-api ./cmd/api

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /app/zmp-api .

EXPOSE 8080

ENTRYPOINT ["./zmp-api"]


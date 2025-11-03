FROM golang:1.25 AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .

ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64
RUN go build -ldflags="-s -w" -o /app/app ./cmd/app

FROM alpine:3.20

RUN apk add --no-cache curl

WORKDIR /app

COPY --from=builder /app/app .
COPY .env .env

USER 1000

EXPOSE 8080

ENTRYPOINT ["/app/app"]

FROM golang:1.26-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /service ./ads/internal/cmd/ads-api

# Alpine rather than scratch: the Compose health check needs wget.
FROM alpine:3.22

RUN apk add --no-cache ca-certificates

COPY --from=build /service /service

USER nobody

ENTRYPOINT ["/service"]

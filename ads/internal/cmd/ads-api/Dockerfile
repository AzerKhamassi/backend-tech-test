FROM golang:1.26-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /service ./ads/internal/cmd/ads-api

# Only the binary is shipped, not the Go toolchain and the sources. Alpine provides the wget used by the health check.
FROM alpine:3.22

# Security updates published since the base image was built.
RUN apk upgrade --no-cache

COPY --from=build /service /service

USER nobody

ENTRYPOINT ["/service"]

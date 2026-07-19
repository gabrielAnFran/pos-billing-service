# Multi-stage build. TARGET selects which binary to produce:
#   cmd/server | cmd/outbox-dispatcher | cmd/worker | tests/mock-mp
# Usage: docker build --build-arg TARGET=cmd/server -t billing-service:server .
FROM golang:1.25-bookworm AS build
ARG TARGET=cmd/server
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/app ./${TARGET}

FROM gcr.io/distroless/static-debian12:nonroot AS runtime
WORKDIR /app
COPY --from=build /out/app /app/app
COPY --from=build /src/migrations /app/migrations
USER nonroot:nonroot
EXPOSE 8082
ENTRYPOINT ["/app/app"]

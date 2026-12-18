FROM golang:1.22-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG SERVICE=aquarium-service
RUN CGO_ENABLED=0 go build -o /out/service ./cmd/${SERVICE}

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=build /out/service /app/service
COPY migrations /app/migrations
COPY api/openapi.yaml /app/api/openapi.yaml
ENV AQUARIUM_MIGRATIONS=/app/migrations/aquarium
ENV SCHEDULE_MIGRATIONS=/app/migrations/schedule
ENV OPENAPI_PATH=/app/api/openapi.yaml
EXPOSE 8080 8081 9090 9091
ENTRYPOINT ["/app/service"]

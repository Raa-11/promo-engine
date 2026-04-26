FROM golang:1.25.6-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
COPY vendor/ vendor/
COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -mod=vendor \
    -trimpath \
    -ldflags="-s -w" \
    -o promo-engine .

FROM registry.access.redhat.com/ubi8/ubi-minimal

RUN microdnf install -y shadow-utils curl && \
    useradd --system --uid 1001 --no-create-home --shell /sbin/nologin appuser && \
    microdnf clean all

WORKDIR /app

COPY --from=builder /app/promo-engine .
COPY --from=builder /app/migrations ./migrations

RUN mkdir -p data/logs && chown -R appuser:appuser /app

USER appuser

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
    CMD curl -sf http://localhost:8080/ping || exit 1

ENTRYPOINT ["./promo-engine"]


# Build stage
FROM golang:1.27.5-bookworm AS builder

WORKDIR /app

# Run build as non-root
RUN mkdir -p /app /tmp/go-build-cache /tmp/go-mod-cache \
    && chown -R 10001:10001 /app /tmp/go-build-cache /tmp/go-mod-cache

USER 10001:10001

ENV GOCACHE=/tmp/go-build-cache
ENV GOMODCACHE=/tmp/go-mod-cache

COPY --chown=10001:10001 go.mod go.sum ./
RUN go mod download

COPY --chown=10001:10001 . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /tmp/api .


# Runtime stage
FROM debian:bookworm-slim@sha256:e67eeead736ff7bbe258ef088bff683635c561b1fcfefad0806c1df4ab49ce0e

WORKDIR /app

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/* \
    && mkdir -p /app/files/uploads \
    && chown -R 10001:10001 /app

COPY --from=builder --chown=10001:10001 /tmp/api .

USER 10001:10001

EXPOSE 8080

CMD ["./api"]

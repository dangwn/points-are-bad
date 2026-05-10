FROM golang:1.26-bookworm AS builder

WORKDIR /src
COPY . .
RUN go mod download
RUN CGO_ENABLED=1 go build -o /out/sheepd ./cmd/sheepd

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates sqlite3 wget && rm -rf /var/lib/apt/lists/*
RUN useradd --create-home --uid 10001 sheep

WORKDIR /app
COPY --from=builder /out/sheepd /usr/local/bin/sheepd

USER sheep
EXPOSE 8484

HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 CMD ["/bin/sh", "-c", "wget -q -O - http://127.0.0.1:8484/healthz >/dev/null 2>&1 || exit 1"]

CMD ["sheepd"]

# goxie

A lightweight, zero-dependency reverse proxy and load balancer built from scratch using the Go standard library. Think of it as a learning-sized [Caddy](https://caddyserver.com/) — which is itself written in Go on top of the same `net/http/httputil.ReverseProxy` core.

## Current features

- Reverse proxying via `httputil.ReverseProxy` (correct response headers, hop-by-hop stripping, streaming, `X-Forwarded-*`)
- Round-robin load balancing across multiple upstreams
- Structured request logging (`log/slog`): method, path, status, latency
- Shared connection-pooling transport with per-phase timeouts
- Graceful shutdown on Ctrl+C

## Usage

```sh
# start a couple of demo backends
go run ./cmd/backend -port 8081
go run ./cmd/backend -port 8082

# start the proxy
go run ./cmd/goxie -listen :8080 -upstreams "http://localhost:8081,http://localhost:8082"

curl http://localhost:8080/hello   # responses alternate between backends
```

## Roadmap (toward Caddy-like features)

1. **JSON config file** (`encoding/json`) — Caddy's native config format too; replaces flags
2. **Health checks** — active (background ticker hitting `/healthz`) and passive (mark upstream down on error); balancer skips down upstreams
3. **Retries / failover** — try the next upstream on dial failure before returning 502
4. **Host/path-based routing** — map hosts or path prefixes to different upstream pools
5. **More balancing strategies** — least-connections, weighted round-robin
6. **TLS termination** — `crypto/tls` with local certs; automatic HTTPS via `golang.org/x/crypto/acme/autocert` is the Caddy signature feature
7. **Rate limiting** — token bucket per client IP
8. **Metrics** — `expvar` (std lib) or Prometheus
9. **Response caching** — honor `Cache-Control`, in-memory LRU

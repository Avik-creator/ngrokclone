# ngrok-clone

Lightweight HTTP reverse-proxy / tunnel demo implemented in Go.

See the demo video: [public/NgROK Clone.mp4](public/NgROK%20Clone.mp4).

Overview

- This project implements a basic HTTP tunneling/reverse-proxy mechanism:
  - Create ephemeral HTTP tunnels (subdomain → target URL) via the HTTP API handled by [`handler.CREATE_TUNNEL`](handler/handler.go).
  - Incoming requests are routed in [`main.reverseProxyHandler`](main.go), which looks up mappings in Redis and proxies requests to the target.
- This is a simple HTTP proxy — not a full ngrok agent-based tunnel. See "Limitations" below.

Files

- [main.go](main.go) — entrypoint and reverse-proxy logic, including [`main.reverseProxyHandler`](main.go).
- [handler/handler.go](handler/handler.go) — API to create tunnels (`[`handler.CREATE_TUNNEL`](handler/handler.go)`).
- [redis/redis_connection.go](redis/redis_connection.go) — Redis connection helper (`[`redis.ConnectToRedis`](redis/redis_connection.go)`).
- [redis/redis_functions.go](redis/redis_functions.go) — helpers to add/delete hash fields in Redis (`[`redis.AddField`](redis/redis_functions.go)`, [`redis.DeleteField`](redis/redis_functions.go)`).
- [.env](.env) — environment variables (REDIS_URL).
- [go.mod](go.mod)
- [public/NgROK Clone.mp4](public/NgROK%20Clone.mp4) — demo video.

Quick start

Prerequisites

- Go (>= 1.25)
- Redis running and reachable from REDIS_URL in [.env](.env). Example .env already points to redis://localhost:6379.

Run

```sh
go run main.go
```

Server listens on 0.0.0.0:8001 by default.

Create a tunnel (API)

- Endpoint: POST /create-tunnel — implemented in [`handler.CREATE_TUNNEL`](handler/handler.go).
- Example:

```sh
curl -X POST http://localhost:8001/create-tunnel \
  -H "Content-Type: application/json" \
  -d '{"target_url":"http://localhost:8080"}'
```

Response contains a generated subdomain and a tunnel URL (example: `abc12345.localhost:8001`).

Accessing a tunnel (host-based routing)

- The server uses the request Host header to determine subdomain routing in [`main.reverseProxyHandler`](main.go).
- Example (replace SUB with the subdomain returned above):

```sh
curl -H "Host: SUB.localhost:8001" http://127.0.0.1:8001/
```

Path-based reverse proxy (legacy mode)

- The proxy also supports path-based routing using the Redis hash `reverse_proxy`.
- There is no HTTP endpoint in the code to add these entries; add them directly in Redis:

```sh
# add mapping: /myapp -> http://localhost:8080
redis-cli HSET reverse_proxy myapp http://localhost:8080

# remove mapping
redis-cli HDEL reverse_proxy myapp

# list mappings
redis-cli HGETALL reverse_proxy
```

Then request:

```sh
curl http://localhost:8001/myapp/
```

Inspect tunnel entries

```sh
# list active subdomain → target mappings
redis-cli HGETALL tunnels
```

Implementation notes and links

- Tunnel creation stores the mapping in Redis using [`redis.AddField`](redis/redis_functions.go).
- Reverse proxy logic reads Redis via [`redis.ConnectToRedis`](redis/redis_connection.go) and proxies using Go's `httputil.NewSingleHostReverseProxy` in [main.go](main.go).
- See code: [`handler/handler.go`](handler/handler.go), [`main.go`](main.go), [`redis/redis_connection.go`](redis/redis_connection.go), [`redis/redis_functions.go`](redis/redis_functions.go).

Limitations / Notable differences from a full ngrok

- This project proxies HTTP(S) only; it does not provide an agent that creates an outbound persistent tunnel from a private machine to a public server.
- Requires the server to be reachable on the network (to expose tunnels publicly you need a public IP / DNS and TLS).
- No authentication, no persistent lifecycle management, and minimal error handling.

If you want to demo the behavior, play the demo

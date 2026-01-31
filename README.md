# Agent-Native Go HTTP Fetcher

> **Status**: Frozen / Production-Ready (v1.0.0)

An ultra-fast, hardened, and agent-native HTTP fetcher microservice written in Go.
Designed as the "hands" for AI agents, providing deterministic, session-aware, and strictly bounded HTTP fetching capabilities.

## 🚀 Key Features

- **HTTP-First Speed**: Optimized `net/http` transport with connection pooling (1000+ idle conns) and forced HTTP/2.
- **Session Management**: Built-in LRU cache for sessions (`MAX_SESSIONS`), maintaining cookie jars per session for CAPTCHA avoidance.
- **Strict & Safe**:
    - **Strict JSON Contract**: Responses are always JSON, with HTML bodies safely escaped.
    - **Streaming**: Responses are streamed with strict `max_bytes` enforcement to prevent memory bloat.
    - **Security**: Strictly validates URL schemes (http/https only), limits redirects (max 5), and filters dangerous headers.
- **Production Ready**: 12-factor config, internal metrics, health checks, and global concurrency limits.

## 🛠️ Configuration

Configure the service via environment variables:

| Variable                | Default          | Description                                    |
|-------------------------|------------------|------------------------------------------------|
| `LISTEN_PORT`           | `:8080`          | Port to listen on                              |
| `MAX_CONCURRENCY`       | `100`            | Global maximum concurrent fetch requests       |
| `MAX_SESSIONS`          | `10000`          | Max number of active sessions (LRU)            |
| `DEFAULT_TIMEOUT_MS`    | `30000`          | Default request timeout in milliseconds        |
| `MAX_RESPONSE_BYTES`    | `10485760` (10MB)| Hard limit on response size                    |
| `IDLE_CONN_TIMEOUT`     | `90s`            | Keep-alive timeout for idle connections        |

## 📦 API Usage

### Endpoint: `POST /fetch`

**Request:**
```json
{
  "url": "https://example.com",
  "method": "GET",
  "session_id": "agent-session-001",
  "timeout_ms": 5000,
  "max_bytes": 1048576,
  "headers": {
    "User-Agent": "MyAgent/1.0"
  }
}
```

**Successful Response (200 OK):**
```json
{
  "status": 200,
  "headers": {
    "Content-Type": "text/html; charset=utf-8"
  },
  "body": "<!doctype html><html>...</html>" // HTML string is JSON escaped
}
```

**Error Response:**
```json
{
  "error": "timeout" // or "invalid_url", "max_bytes_exceeded", etc.
}
```

### Observability
- **Health Check**: `GET /health` -> `200 OK`
- **Metrics**: `GET /metrics` -> JSON stats (`active_requests`, `total_errors`, etc.)

## 🏗️ Build & Run

### Local
```bash
go mod download
go build -o fetcher-service cmd/fetcher/main.go
export LISTEN_PORT=:8080
./fetcher-service
```

### Docker
```bash
docker build -t go-fetcher .
docker run -p 8080:8080 -e MAX_CONCURRENCY=50 go-fetcher
```

## ⚠️ Hard Constraints (Architecture)
This service is designed to be a **pure infrastructure primitive**.
- **NO** HTML parsing or extraction logic.
- **NO** Database or Redis dependencies.
- **NO** Retries (fail fast).
- **NO** External API calls (other than the target URL).

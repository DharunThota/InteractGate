# Interactsh Wrapper Service

A production-ready REST API wrapper for [Interactsh](https://github.com/projectdiscovery/interactsh) - test for out-of-band interactions with powerful filtering and export capabilities.

```
┌──────────────┐      REST API       ┌─────────────────────┐      Polling      ┌──────────────┐
│   Client     │ ◄──────────────────► │  Wrapper Service    │ ◄────────────────► │  Interactsh  │
│ (curl/app)   │   JSON Requests      │  (Session Manager)  │   Every 5s         │   Server     │
└──────────────┘                      └─────────────────────┘                    └──────────────┘
                                               │
                                               │ Stores & Filters
                                               ▼
                                      ┌─────────────────┐
                                      │  Interactions   │
                                      │  (HTTP/DNS/etc) │
                                      └─────────────────┘
```

## Features

### Core Functionality
- **Multi-User Sessions**: Isolated sessions with automatic cleanup
- **Real-time Polling**: Auto-fetch interactions every 5 seconds
- **Thread-Safe**: Concurrent access with mutex locks
- **Docker Ready**: Single-command deployment

### Smart Filtering
- **Protocol Filter**: HTTP, DNS, SMTP, etc.
- **IP Filtering**: Unique IPs only, CIDR exclusion
- **Time Range**: Filter by timestamp or delay
- **Advanced Queries**: Combine multiple filters

### Export Options
- **HAR Format**: Import into DevTools/Burp Suite
- **Curl Scripts**: Replay requests instantly
- **JSON Export**: Raw interaction data

## Architecture

```
interactsh-wrapper/
├── main.go              # Entry point, router setup
├── models/
│   └── types.go        # Data structures (Request/Response types)
└── processor/
    ├── session.go      # Session lifecycle & management
    ├── handlers.go     # HTTP handlers (getURL, getInteractions, export)
    ├── filters.go      # Smart filtering logic
    ├── export.go       # HAR/curl/JSON export
    └── middleware.go   # Logging & CORS
```

**Flow:**
```
Request → Middleware (CORS/Logging) → Handler → Session Manager → Interactsh Client
                                         ↓
                                     Filters → Export
```

## API Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/getURL` | GET | Generate new Interactsh URL |
| `/api/getInteractions` | POST | Get interactions (with filters) |
| `/api/export` | GET | Export as HAR/curl/JSON |
| `/health` | GET | Service health check |

### Basic Usage

```bash
# 1. Get URL
curl http://localhost:8081/api/getURL

# 2. Get Interactions
curl -X POST http://localhost:8081/api/getInteractions \
  -H "Content-Type: application/json" \
  -d '{"url": "YOUR_URL_HERE"}'

# 3. Export as curl script
curl "http://localhost:8081/api/export?url=YOUR_URL&format=curl"
```

### Smart Filtering

```json
{
  "url": "c23b2la0kl1krjcrdj10cndmnioyyyyyn.oast.pro",
  "filters": {
    "protocols": ["http", "dns"],
    "unique_only": true,
    "exclude_ips": ["10.0.0.0/8"],
    "min_delay": 30
  }
}
```

**Filter Options:**
- `protocols`: Only HTTP/DNS/SMTP interactions
- `unique_only`: One interaction per IP
- `exclude_ips`: Skip internal IPs (supports CIDR)
- `min_delay`: Minimum seconds since URL creation

## Quick Start

### Prerequisites
- **Docker**: 20.10+ (recommended)
- **OR Go**: 1.23+ (for local development)

### Option 1: Docker (Easiest)

```bash
# Clone and start
git clone <repository>
cd interactsh-wrapper
docker-compose up --build

# Service available at http://localhost:8081
```

**What happens:**
```
Step 1: Pull Go 1.23 image
Step 2: Download dependencies
Step 3: Build binary
Step 4: Package in Alpine Linux
Step 5: Start service on port 8081
```

### Option 2: Local Development

```bash
# 1. Install Go 1.23+
# Download from https://go.dev/dl/

# 2. Clone repository
git clone <repository>
cd interactsh-wrapper

# 3. Install dependencies
go mod download

# 4. Run directly
go run .

# OR build and run
go build -o server
./server  # Windows: server.exe
```

**Service starts on:** `http://localhost:8080`

### Quick Test

```bash
# Get URL
URL=$(curl -s http://localhost:8081/api/getURL | jq -r '.url')
echo "Test URL: $URL"

# Trigger interaction
curl "https://$URL"

# Wait 10 seconds
sleep 10

# Get interactions
curl -X POST http://localhost:8081/api/getInteractions \
  -H "Content-Type: application/json" \
  -d "{\"url\": \"$URL\"}" | jq
```

## Testing

### Postman Collection

A complete Postman collection is included in `configs/Interactsh_Wrapper.postman_collection.json` with:

- **21 pre-configured requests** covering all endpoints
- **Auto-populating variables** (automatically extracts URLs from responses)
- **Test scripts** for validation
- **Examples** for all filtering and export features

**Import into Postman:**
1. Open Postman
2. Click "Import" → Select `configs/Interactsh_Wrapper.postman_collection.json`
3. Update base URL if needed (default: `http://localhost:8081`)
4. Run requests sequentially to see automatic variable population

See [Postman Collection Guide](./POSTMAN_GUIDE.md) for detailed documentation.

## Usage Examples

### Example 1: Filter HTTP Only

```bash
curl -X POST http://localhost:8081/api/getInteractions \
  -H "Content-Type: application/json" \
  -d '{
    "url": "YOUR_URL",
    "filters": {"protocols": ["http"]}
  }'
```

### Example 2: Exclude Internal IPs

```bash
curl -X POST http://localhost:8081/api/getInteractions \
  -H "Content-Type: application/json" \
  -d '{
    "url": "YOUR_URL",
    "filters": {
      "exclude_ips": ["10.0.0.0/8", "192.168.0.0/16"]
    }
  }'
```

### Example 3: Export to HAR

```bash
# Export all interactions as HAR file
curl "http://localhost:8081/api/export?url=YOUR_URL&format=har" -o interactions.har

# Import into:
# - Chrome DevTools (Network tab → right-click → Import HAR)
# - Burp Suite (Proxy → HTTP history → Import)
```

### Example 4: Replay with Curl

```bash
# Generate curl script
curl "http://localhost:8081/api/export?url=YOUR_URL&format=curl" -o replay.sh

# Execute to replay all requests
bash replay.sh
```

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Server listen port |

### Session Lifecycle

```
┌─────────────┐
│ Create URL  │ → Session Created (UUID)
└─────────────┘
       ↓
┌─────────────┐
│   Polling   │ → Every 5 seconds
└─────────────┘
       ↓
┌─────────────┐
│  Inactive   │ → 1 hour timeout
│  > 1 hour   │
└─────────────┘
       ↓
┌─────────────┐
│   Cleanup   │ → Auto-deleted
└─────────────┘
```

### Technical Highlights

- **Concurrency**: Thread-safe with `sync.RWMutex`
- **Polling**: Goroutines per session (5s interval)
- **Cleanup**: Background routine (10min interval)
- **Memory**: Auto-cleanup prevents leaks

## Building from Source

### Docker Build

```bash
# Standard build
docker build -t interactsh-wrapper .

# Fast build (with cache)
DOCKER_BUILDKIT=1 docker build -t interactsh-wrapper .

# Multi-platform build
docker buildx build --platform linux/amd64,linux/arm64 -t interactsh-wrapper .
```

### Local Build

```bash
# Build binary
go build -o interactsh-wrapper .

# Build with optimizations
CGO_ENABLED=0 go build -ldflags="-s -w" -o interactsh-wrapper .

# Cross-compile for Linux
GOOS=linux GOARCH=amd64 go build -o interactsh-wrapper-linux .
```

## Monitoring

### Health Check
```bash
curl http://localhost:8081/health
# {"status":"healthy","active_sessions":3,"timestamp":"2026-01-11T..."}
```

### Logs
```
[2026-01-11 10:30:00] Starting Interactsh Wrapper Service on port 8081
[2026-01-11 10:30:05] [POST] /api/getURL 127.0.0.1:54321
[2026-01-11 10:30:05] Request completed in 125ms
[2026-01-11 10:30:15] Session abc123: Received HTTP interaction from 1.2.3.4
```

## Troubleshooting

| Issue | Solution |
|-------|----------|
| No interactions received | Wait 5-10s, check internet access, verify URL |
| Session not found | Session expired (1hr), create new URL |
| Port already in use | Change port in docker-compose.yml: `"8082:8080"` |
| Docker build fails | Run `go mod download` locally first |

### Debug Commands

```bash
# Check if service is running
curl http://localhost:8081/health

# View Docker logs
docker-compose logs -f

# Check active containers
docker ps

# Restart service
docker-compose restart
```

## Use Cases

```
Security Testing          │  Bug Bounty              │  Monitoring
─────────────────────────┼─────────────────────────┼──────────────────────
• SSRF detection         │  • Blind XSS testing     │  • Webhook testing
• XXE exploitation       │  • OOB data exfiltration │  • DNS monitoring
• Template injection     │  • Callback validation   │  • HTTP callback logs
• Command injection      │  • RCE verification      │  • Integration testing
```

## API Response Examples

<details>
<summary><b>GET /api/getURL</b></summary>

```json
{
  "session_id": "a1b2c3d4-e5f6-4g7h-8i9j-0k1l2m3n4o5p",
  "url": "cxqd5h2vtc1pe87ghtjg60rdz9yyyyyyn.oast.pro",
  "message": "Session created successfully. Use this URL for testing."
}
```
</details>

<details>
<summary><b>POST /api/getInteractions</b></summary>

```json
{
  "url": "cxqd5h2vtc1pe87ghtjg60rdz9yyyyyyn.oast.pro",
  "count": 2,
  "interactions": [
    {
      "protocol": "http",
      "full_id": "cxqd5h2vtc1pe87ghtjg60rdz9yyyyyyn",
      "remote_address": "203.0.113.42:54321",
      "timestamp": "2026-01-11T10:30:15Z",
      "raw_request": "GET / HTTP/1.1\nHost: ...",
      "raw_response": "HTTP/1.1 200 OK\n..."
    }
  ]
}
```
</details>

## Contributing

Contributions welcome! Areas of interest:
- Additional export formats (PCAP, XML)
- Advanced filtering options
- Webhook notifications
- Prometheus metrics

## License

Built on [Interactsh](https://github.com/projectdiscovery/interactsh) (MIT License)

## Links

- [Interactsh Documentation](https://docs.projectdiscovery.io/tools/interactsh/overview)
- [Advanced Features Guide](./ADVANCED_FEATURES.md)
- [Postman Collection Guide](./POSTMAN_GUIDE.md
# Gemini API Backend

A secure, production-ready Go backend for Google's Gemini AI API with rate limiting, XSS protection, and comprehensive security features.

## Features

- **Gemini AI Integration**: Full support for Gemini models (gemini-1.5-pro, gemini-1.5-flash, etc.)
- **Rate Limiting**: Token bucket algorithm with configurable limits per IP
- **Security Features**:
  - XSS protection with input sanitization
  - SQL injection prevention
  - CORS configuration
  - Security headers (Helmet)
  - Content Security Policy
  - Request body size limits
- **Containerization**: Docker and Podman support with multi-stage builds
- **Production Ready**: Minimal scratch-based images, health checks, and proper error handling

## Project Structure

```
gemini-api-backend/
├── config/          # Configuration management
├── handlers/        # HTTP request handlers
├── middleware/      # Custom middleware (rate limiting, security)
├── main.go          # Application entry point
├── Dockerfile       # Multi-stage Docker build
├── podman-compose.yml
├── docker-compose.yml
├── Makefile         # Build and deployment commands
└── .env.example     # Environment variables template
```

## Prerequisites

- Go 1.22 or higher
- Podman or Docker
- Gemini API Key from [Google AI Studio](https://aistudio.google.com/app/apikey)

## Quick Start

### 1. Clone and Setup

```bash
cd gemini-api-backend
cp .env.example .env
```

### 2. Configure Environment

Edit `.env` and add your Gemini API key:

```env
GEMINI_API_KEY=your_actual_api_key_here
PORT=8080
ENVIRONMENT=production
ALLOWED_ORIGINS=https://yourdomain.com
RATE_LIMIT=10
RATE_WINDOW=60
```

### 3. Run with Podman (Recommended)

```bash
# Using Makefile
make podman-build
make podman-run

# Or using podman-compose
podman-compose up -d

# View logs
make podman-logs
```

### 4. Run with Docker

```bash
# Using Makefile
make docker-build
make docker-run

# Or using docker-compose
docker-compose up -d

# View logs
make docker-logs
```

### 5. Run Locally (Development)

```bash
# Install dependencies
make install-deps

# Run the application
make run

# Or with hot reload (requires air)
make install-air
make dev
```

## API Endpoints

### Health Check
```bash
GET /health
```

Response:
```json
{
  "status": "healthy",
  "service": "gemini-api-backend"
}
```

### Generate Content
```bash
POST /api/v1/generate
Content-Type: application/json

{
  "prompt": "Explain quantum computing in simple terms",
  "model": "gemini-1.5-flash",
  "temperature": 0.7,
  "max_tokens": 1000
}
```

Response:
```json
{
  "text": "Quantum computing is...",
  "model": "gemini-1.5-flash",
  "timestamp": "2025-01-23T10:30:00Z"
}
```

### Chat
```bash
POST /api/v1/chat
Content-Type: application/json

{
  "messages": [
    {"role": "user", "content": "What is AI?"},
    {"role": "assistant", "content": "AI stands for..."},
    {"role": "user", "content": "Tell me more"}
  ],
  "model": "gemini-1.5-flash",
  "temperature": 0.7
}
```

## Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `GEMINI_API_KEY` | Your Gemini API key (required) | - |
| `PORT` | Server port | 8080 |
| `ENVIRONMENT` | Environment (development/production) | development |
| `ALLOWED_ORIGINS` | CORS allowed origins (comma-separated) | * |
| `RATE_LIMIT` | Max requests per window | 10 |
| `RATE_WINDOW` | Rate limit window in seconds | 60 |

### Supported Models

- `gemini-1.5-pro`
- `gemini-1.5-flash`
- `gemini-1.0-pro`
- `gemini-pro`
- `gemini-pro-vision`

## Security Features

### Rate Limiting
- Token bucket algorithm per IP address
- Configurable requests per time window
- Automatic cleanup of old visitor data

### XSS Protection
- Input sanitization on all POST/PUT/PATCH requests
- HTML entity encoding
- Pattern detection for script injection
- Security headers via Helmet middleware

### SQL Injection Prevention
- Pattern matching for common SQL injection attempts
- Input validation and sanitization

### Security Headers
- `X-Content-Type-Options: nosniff`
- `X-Frame-Options: DENY`
- `X-XSS-Protection: 1; mode=block`
- `Strict-Transport-Security`
- `Content-Security-Policy`
- `Referrer-Policy: no-referrer`

### Container Security
- Multi-stage builds for minimal attack surface
- Scratch-based final image (no shell, no packages)
- Read-only filesystem
- No new privileges
- Temporary filesystem for /tmp

## Makefile Commands

```bash
make help                  # Show all available commands
make build                 # Build the Go binary
make run                   # Run locally
make test                  # Run tests

# Podman commands
make podman-build          # Build Podman image
make podman-run            # Run with Podman
make podman-stop           # Stop Podman container
make podman-logs           # View logs
make podman-compose-up     # Start with podman-compose
make podman-compose-down   # Stop podman-compose

# Docker commands
make docker-build          # Build Docker image
make docker-run            # Run with Docker
make docker-stop           # Stop Docker container
make docker-logs           # View logs
make docker-compose-up     # Start with docker-compose
make docker-compose-down   # Stop docker-compose
```

## Example cURL Requests

### Generate Content
```bash
curl -X POST http://localhost:8080/api/v1/generate \
  -H "Content-Type: application/json" \
  -d '{
    "prompt": "Write a haiku about programming",
    "model": "gemini-1.5-flash",
    "temperature": 0.9
  }'
```

### Chat
```bash
curl -X POST http://localhost:8080/api/v1/chat \
  -H "Content-Type: application/json" \
  -d '{
    "messages": [
      {"role": "user", "content": "Hello, how are you?"}
    ],
    "model": "gemini-1.5-flash"
  }'
```

## Deployment

### Deploy to Vercel

While this is a Go backend, you can deploy it to various platforms:

1. **Railway**: Push to GitHub and connect repository
2. **Fly.io**: `flyctl launch` and `flyctl deploy`
3. **Google Cloud Run**:
   ```bash
   gcloud run deploy gemini-api --source .
   ```

### Environment Variables in Production

Make sure to set these in your deployment platform:
- `GEMINI_API_KEY`
- `ALLOWED_ORIGINS` (your frontend URL)
- `ENVIRONMENT=production`
- `RATE_LIMIT` (adjust based on your needs)

## Health Checks

The `/health` endpoint is configured for container orchestration platforms:

```yaml
healthcheck:
  test: ["CMD-SHELL", "wget --spider http://localhost:8080/health"]
  interval: 30s
  timeout: 10s
  retries: 3
  start_period: 40s
```

## Error Handling

The API returns consistent error responses:

```json
{
  "error": "Error message",
  "code": 400
}
```

Common error codes:
- `400`: Bad Request (invalid input)
- `403`: Forbidden (leaked API key)
- `415`: Unsupported Media Type
- `429`: Too Many Requests (rate limited)
- `500`: Internal Server Error

## Performance

- Minimal memory footprint with scratch-based image
- Efficient token bucket rate limiting
- Connection pooling for Gemini API
- Request timeout of 30 seconds

## Troubleshooting

### API Key Issues
If you get a 403 error about a leaked API key:
1. Go to [Google AI Studio](https://aistudio.google.com/app/apikey)
2. Create a new API key
3. Update your `.env` file
4. Restart the container

### Rate Limiting
If you're being rate limited:
- Increase `RATE_LIMIT` in `.env`
- Increase `RATE_WINDOW` for longer time windows

### CORS Issues
Update `ALLOWED_ORIGINS` to include your frontend domain:
```env
ALLOWED_ORIGINS=https://yourfrontend.com,https://www.yourfrontend.com
```

## License

MIT

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

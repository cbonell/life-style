# Lifestyle & Exploration Social Platform

A social media platform tailored towards lifestyle and exploration with Spotify integration.

## Quick Start

```bash
# Start development environment
make dev

# Or manually
docker-compose -f docker-compose.dev.yml up
```

API available at: http://localhost:8080

## Test the API

```bash
# Health check
curl http://localhost:8080/health

# Register a user
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","username":"testuser","password":"password123"}'

# Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'
```

## Available Commands

- `make dev` - Start development environment
- `make up` - Start services in background
- `make down` - Stop all services
- `make logs` - View logs
- `make clean` - Remove all data and start fresh
- `make psql` - Connect to database
- `make redis-cli` - Connect to Redis

## Tech Stack

- **Backend**: Go 1.22 + Gin
- **Database**: PostgreSQL 16
- **Cache**: Redis 7
- **Container**: Docker + Docker Compose

## Project Structure

```
backend/
├── cmd/api/              # Application entry point
├── internal/
│   ├── config/          # Configuration
│   ├── database/        # Database & migrations
│   ├── handlers/        # HTTP handlers
│   ├── middleware/      # Auth, CORS, logging
│   ├── models/          # Data models
│   ├── repository/      # Data access layer
│   └── service/         # Business logic
```

## Next Steps

1. ✅ Backend is running
2. Add Spotify OAuth integration
3. Build React Native mobile app
4. Build Next.js web app
5. Add social features
6. Integrate ML recommendations

For full documentation, see the artifacts above.

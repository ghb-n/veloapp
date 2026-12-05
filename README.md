<div align="center">

<img src="assets/logo.png" alt="Velo" width="420" />

**Real-time messaging, built for speed and privacy.**

[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?style=flat-square&labelColor=555555)](https://go.dev/)
[![C++](https://img.shields.io/badge/C++-20-02569B?style=flat-square&labelColor=555555)](https://isocpp.org/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15-4169E1?style=flat-square&labelColor=555555)](https://www.postgresql.org/)
[![Docker](https://img.shields.io/badge/Docker-24%2B-2496ED?style=flat-square&labelColor=555555)](https://www.docker.com/)
[![License](https://img.shields.io/badge/license-MIT-blue?style=flat-square&labelColor=555555)](LICENSE)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen?style=flat-square&labelColor=555555)](https://github.com/ghb-n/veloapp/pulls)
[![Go Report Card](https://goreportcard.com/badge/github.com/ghb-n/veloapp/veloapi)](https://goreportcard.com/report/github.com/ghb-n/veloapp/veloapi)

</div>

---

## Overview

Velo is a real-time messaging application designed around three principles: **messages should arrive instantly**, **conversations should remain private**, and **the codebase should be straightforward to read, extend, and deploy**.

The service is a compact Go backend exposing a REST API, gRPC services, and a persistent WebSocket channel for live delivery. State lives in PostgreSQL. Clients are built with C++, delivering a consistent native experience on Linux Desktop (with Tauri/Qt planned).

Velo is developed in the open as a reference implementation of a production-shaped messaging stack.

---

## Features

| Capability | Status | Notes |
|---|:---:|---|
| **User registration & login** | ✅ | `POST /register`, `POST /login` with bcrypt, auto-generated usernames |
| **Display name support** | ✅ | Optional `display_name` separate from account name |
| **Auto migrations** | ✅ | Schema versioning on startup, idempotent, tracked in `schema_migrations` |
| **Real-time message delivery** | ✅ | Messages persisted, then broadcast over WebSocket to subscribed clients |
| **One-to-one conversations** | ✅ | Direct-message model with per-user conversation state |
| **Group rooms** | ✅ | Multi-member rooms sharing the same message pipeline as direct chats |
| **Image sharing** | ✅ | Attachments uploaded and delivered as part of the message payload |
| **Chronological identifiers** | ✅ | 64-bit Snowflake IDs — sortable, unique, safe across API nodes |
| **Docker-based deployment** | ✅ | One command brings up the API and database together |
| **Login/Register UI** | ✅ | Light theme, brand gradients, smooth animations, RFC-compliant email validation |
| **gRPC Auth Service** | ✅ | Protocol Buffers + gRPC for internal service communication |
| **End-to-end encryption** | 🚧 | In active design; see [Roadmap](#roadmap) |
| **Presence, read receipts, push** | 🚧 | Scheduled for a future release |
| **Message reactions & editing** | 🚧 | Planned for v1.1 |

---

## Architecture

```
                     ┌──────────────────────────────────────┐
                     │            velo_desktop/ (C++)       │
                     │                                      │
                     │   ┌────────────┐   ┌─────────────┐   │
                     │   │  UI layer  │   │  Realtime   │   │
                     │   │   (C++)    │   │   client    │   │
                     │   └─────┬──────┘   └──────┬──────┘   │
                     └─────────┼─────────────────┼──────────┘
                               │ REST / JSON      │ WebSocket
                               ▼                 ▼
                     ┌──────────────────────────────────────┐
                     │             velo-api/ (Go)           │
                     │                                      │
                     │   ┌────────────┐   ┌─────────────┐   │
                     │   │  HTTP API  │   │  WebSocket  │   │
                     │   │  handlers  │   │     hub     │   │
                     │   └─────┬──────┘   └──────┬──────┘   │
                     │         └────────┬────────┘          │
                     │           ┌──────▼──────┐            │
                     │           │  Service /  │            │
                     │           │  repository │            │
                     │           └──────┬──────┘            │
                     └──────────────────┼───────────────────┘
                                        │ SQL
                              ┌──────────▼──────────┐
                              │     PostgreSQL 15   │
                              │      (Docker)      │
                              └─────────────────────┘
```

### Backend — `velo-api/`

| Technology | Purpose |
|---|---|
| **Go 1.26** | Service runtime; statically compiled with a small dependency surface |
| **Gin** | HTTP router with middleware (logging, recovery, CORS, rate limiting) |
| **gRPC** | Internal service communication (Auth service) |
| **Protocol Buffers** | Schema-first API definitions |
| **pgx/v5** | PostgreSQL driver with connection pooling |
| **golang.org/x/crypto/bcrypt** | Password hashing |
| **github.com/golang-jwt/jwt/v5** | JWT tokens (access + refresh) |
| **go.uber.org/fx** | Dependency injection & application lifecycle |
| **go.uber.org/zap** | Structured logging |
| **bwmarrin/snowflake** | Distributed unique ID generation |
| **PostgreSQL 15** | Durable storage for accounts, conversations, messages, attachments |
| **Docker** | Multi-stage build → minimal runtime image from static binary |
| **Docker Compose** | Local orchestration of the API, database, and optional services |
| **Embedded migrations** | `go:embed` SQL migrations applied on startup |

### Frontend — `velo_desktop/`

| Technology | Purpose |
|---|---|
| **C++20** | Native performance, zero-cost abstractions |
| **CMake** | Cross-platform build system |
| **WebSocket++ / Boost.Beast** | Real-time communication (planned) |
| **Qt 6 / Tauri** | Cross-platform UI framework (evaluation phase) |
| **OpenSSL / libsodium** | Cryptography for E2E encryption (planned) |

---

## Engineering Notes

### Distributed Snowflake IDs

Messages, users, and conversations are keyed by 64-bit Snowflake IDs rather than sequential integers. The identifier encodes its own timestamp, which means:

- **Chronological ordering** — sorting by ID is sorting by creation time, with no additional index or column
- **Global uniqueness** — no cross-node coordination is required
- **Horizontal scalability** — multiple API instances generate IDs concurrently without collisions

Layout: `1 unused bit` · `41 timestamp bits` · `10 node bits` · `12 sequence bits`, supporting thousands of operations per second per node.

### WebSocket Message Broadcasting

Clients upgrade to a WebSocket on connect and subscribe to the conversations they participate in. When a message arrives:

1. The API persists it to PostgreSQL
2. The message is published through the WebSocket hub to every subscribed recipient
3. Clients reconcile against the persisted ID, so ordering remains deterministic even when frames race

Group rooms and direct messages share the same delivery path, which keeps server-side logic uniform and auditable.

### gRPC Auth Service

Authentication is handled by a dedicated gRPC service defined via Protocol Buffers:

```protobuf
service AuthService {
  rpc Login (LoginRequest) returns (LoginResponse);
  rpc Register (RegisterRequest) returns (RegisterResponse);
  rpc RefreshToken (RefreshRequest) returns (TokenResponse);
  rpc ValidateToken (ValidateRequest) returns (ValidateResponse);
}
```

This separation allows the auth logic to evolve independently and be consumed by other services (e.g., a future media service or notification service).

### End-to-End Encryption (In Progress)

Message encryption is designed to live entirely on the client, so the server handles ciphertext only. The planned implementation covers:

- **X25519** key exchange for pairwise sessions
- **Double Ratchet** for forward-secret message keys
- **Client-side key verification** for authenticating conversation participants
- **Post-quantum readiness** with ML-KEM-768 (Kyber) hybrid key exchange

---

## Project Structure

```
veloapp/
├── .github/                    # GitHub Actions CI/CD
├── assets/                     # Logos, icons, branding
├── nginx/                      # Nginx reverse proxy config (production)
├── prometheus/                 # Prometheus monitoring config
├── grafana/                    # Grafana dashboards & provisioning
├── promtail/                   # Log shipping config
├── certbot/                    # Let's Encrypt SSL certificates
├── velo_api/                   # Go Backend
│   ├── cmd/                    # Application entry points
│   │   └── main.go
│   ├── internal/
│   │   ├── auth/               # Authentication (gRPC + HTTP)
│   │   │   ├── pb/             # Generated Protocol Buffers
│   │   │   ├── auth.proto      # Protobuf definitions
│   │   │   ├── auth.go         # Fx module wiring
│   │   │   ├── auth_service.go # gRPC service implementation
│   │   │   └── server.go       # gRPC server lifecycle
│   │   ├── config/             # Configuration management
│   │   ├── database/           # Database connection & migrations
│   │   ├── messaging/          # Message handling (planned)
│   │   ├── conversation/       # Conversation management (planned)
│   │   ├── websocket/          # WebSocket hub (planned)
│   │   └── middleware/         # HTTP middleware (planned)
│   ├── migrations/             # SQL migrations (embedded)
│   ├── Dockerfile              # Multi-stage build
│   ├── go.mod / go.sum         # Go dependencies
│   └── .env.example            # Environment variables template
├── velo_desktop/               # C++ Desktop Client
│   ├── src/                    # Source files
│   ├── include/                # Headers
│   ├── assets/                 # UI assets
│   ├── CMakeLists.txt          # Build configuration
│   └── Dockerfile              # Client container (planned)
├── docker-compose.yml          # Development environment
├── docker-compose.example.yml  # Production reference
├── .env.example                # Root environment template
├── .dockerignore               # Docker build exclusions
├── .gitignore                  # Git exclusions
├── LICENSE                     # MIT License
└── README.md                   # This file
```

---

## Getting Started

### Prerequisites

- [Docker](https://docs.docker.com/get-docker/) ≥ 24.0 and [Docker Compose](https://docs.docker.com/compose/install/) ≥ 2.20
- [Go 1.26+](https://go.dev/dl/) — only if running the API without Docker
- [CMake 3.25+](https://cmake.org/download/) & C++20 compiler — for desktop client
- [Protocol Buffers Compiler](https://grpc.io/docs/protoc-installation/) — for regenerating gRPC code

### Quick Start (Development)

```bash
# 1. Clone the repository
git clone https://github.com/ghb-n/veloapp.git
cd veloapp

# 2. Configure environment
cp .env.example .env
cp velo_api/.env.example velo_api/.env
# Edit .env files with your settings (defaults work for local dev)

# 3. Start the stack
docker-compose up --build

# 4. Verify services
curl http://localhost:8081/health
# gRPC: grpcurl -plaintext localhost:50051 list
```

The API will be available at:
- **HTTP**: `http://localhost:8081`
- **gRPC**: `localhost:50051`
- **PostgreSQL**: `localhost:5433` (user: `velo`, pass: `secretpassword`, db: `velodb`)

Optional tools (profiles):
```bash
# Database UI
docker-compose --profile tools up pgadmin
# http://localhost:5050 (admin@velo.local / admin)

# Caching
docker-compose --profile cache up redis
```

### Running Without Docker (Local Development)

```bash
# 1. Start PostgreSQL (or use existing instance)
docker run -d --name velo_db \
  -e POSTGRES_USER=velo -e POSTGRES_PASSWORD=secretpassword -e POSTGRES_DB=velodb \
  -p 5433:5432 postgres:15-alpine

# 2. Configure API
cd velo_api
cp .env.example .env
# Edit .env: DATABASE_URL=postgresql://velo:secretpassword@localhost:5433/velodb?sslmode=disable

# 3. Run migrations & start
go run ./cmd/main.go

# 4. Run desktop client (when ready)
cd ../velo_desktop
mkdir build && cd build
cmake .. -DCMAKE_BUILD_TYPE=Debug
make -j$(nproc)
./velo_desktop
```

---

## Configuration

### Environment Variables

All configuration is via environment variables. See the example files for all available options:

| File | Purpose |
|---|---|
| `.env.example` | Root-level defaults (database, ports, feature flags) |
| `velo_api/.env.example` | API-specific config (JWT, rate limits, WebSocket, uploads, etc.) |

Key variables:

| Variable | Description | Default |
|---|---|---|
| `DATABASE_URL` | PostgreSQL connection string | (required) |
| `PORT` / `API_PORT` | HTTP API port | `8080` |
| `GRPC_PORT` | gRPC server port | `50051` |
| `JWT_SECRET` | Token signing secret (32+ chars!) | (required) |
| `BCRYPT_COST` | Password hashing cost | `12` |
| `SNOWFLAKE_NODE_ID` | Unique node ID (1-1023) | `1` |
| `LOG_LEVEL` | Log verbosity | `info` |
| `GIN_MODE` | Gin framework mode | `debug` |

### Docker Secrets (Production)

For production, use Docker secrets instead of env files:

```yaml
secrets:
  db_password:
    file: ./secrets/db_password.txt
  jwt_secret:
    file: ./secrets/jwt_secret.txt

services:
  api:
    secrets:
      - db_password
      - jwt_secret
    environment:
      DB_PASSWORD_FILE: /run/secrets/db_password
      JWT_SECRET_FILE: /run/secrets/jwt_secret
```

---

## API Reference

### Authentication (HTTP)

| Method | Endpoint | Description |
|---|---|---|
| `POST` | `/api/v1/register` | Register new account |
| `POST` | `/api/v1/login` | Login, returns access + refresh token |
| `POST` | `/api/v1/refresh` | Refresh access token |
| `GET` | `/api/v1/me` | Get current user profile |

### Authentication (gRPC)

```bash
# List services
grpcurl -plaintext localhost:50051 list

# Call Login
grpcurl -plaintext -d '{"email":"user@example.com","password":"secret"}' \
  localhost:50051 auth.AuthService/Login
```

### WebSocket

```
WS  ws://localhost:8081/ws?token=<access_token>
```

Messages are JSON with `type`, `payload`, and `id` fields.

---

## Development

### Code Generation

```bash
# Regenerate gRPC/Protobuf code (requires protoc, protoc-gen-go, protoc-gen-go-grpc)
cd velo_api
make proto

# Or manually:
protoc --go_out=./internal/auth/pb --go-grpc_out=./internal/auth/pb \
  --go_opt=paths=source_relative --go-grpc_opt=paths=source_relative \
  internal/auth/auth.proto
```

### Database Migrations

Migrations are embedded and run automatically on startup. To create a new migration:

```bash
# 1. Create SQL file in velo_api/migrations/ with next version number
#    e.g., 003_add_reactions.sql

# 2. Migration runs on next API start (idempotent)
```

### Testing

```bash
# Go tests
cd velo_api
go test ./... -v -race -coverprofile=coverage.out
go tool cover -html=coverage.out

# C++ tests (when added)
cd velo_desktop/build
ctest --output-on-failure
```

### Linting & Formatting

```bash
# Go
cd velo_api
golangci-lint run
gofmt -l -w .

# C++
cd velo_desktop
clang-format -i src/**/*.cpp include/**/*.h
```

---

## Deployment

### Production Checklist

- [ ] Generate strong `JWT_SECRET` (`openssl rand -base64 32`)
- [ ] Use Docker secrets for all sensitive values
- [ ] Set `GIN_MODE=release`
- [ ] Configure TLS/SSL (Let's Encrypt via certbot or load balancer)
- [ ] Set up PostgreSQL backups (WAL-G, pgBackRest, or cloud managed)
- [ ] Configure log aggregation (Loki, ELK, or cloud logging)
- [ ] Set up monitoring (Prometheus + Grafana dashboards included)
- [ ] Configure alerting (PagerDuty, Opsgenie, etc.)
- [ ] Run database migrations before deploy
- [ ] Health checks passing (`/health`, gRPC health)
- [ ] Rate limiting configured for public endpoints

### Docker Production Build

```bash
# Build production image
docker build -t veloapi:latest -f velo_api/Dockerfile --target production velo_api

# Deploy with production compose
docker-compose -f docker-compose.example.yml up -d
```

### Kubernetes (Helm chart planned)

See `helm/` directory (coming soon) for Kubernetes manifests.

---

## Roadmap

### v1.0 — Core Messaging
- [x] User authentication (register, login, JWT)
- [x] Direct messages
- [x] Group rooms
- [x] Image attachments
- [x] WebSocket real-time delivery
- [x] Snowflake IDs
- [x] Auto migrations
- [ ] End-to-end encryption (X25519 + Double Ratchet)
- [ ] Message search
- [ ] Push notifications (Firebase/APNs/UnifiedPush)

### v1.1 — Rich Communication
- [ ] Message reactions
- [ ] Message editing / deletion
- [ ] Read receipts
- [ ] Typing indicators
- [ ] Presence (online/offline/away)
- [ ] Threaded replies

### v1.2 — Platform Expansion
- [ ] Web client (React + Tauri)
- [ ] iOS app (SwiftUI)
- [ ] Android app (Kotlin + Compose)
- [ ] Desktop: Windows/macOS/Linux packages

### v2.0 — Scale & Enterprise
- [ ] Multi-region deployment
- [ ] Message retention policies
- [ ] Audit logging
- [ ] SSO (OIDC/SAML)
- [ ] Bot / webhook API
- [ ] Federation (Matrix-compatible)

---

## Contributing

We welcome contributions! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Development Principles

- **Simplicity over cleverness** — Code should be boring and obvious
- **Explicit over implicit** — No magic, no hidden control flow
- **Types over tests** — Lean on the type system; test behavior, not implementation
- **Security by default** — Fail closed, validate input, use parameterized queries
- **Observability built-in** — Logs, metrics, traces from day one

---

## License

Released under the **MIT License**.

This project may be used, modified, and redistributed — including commercially — under the terms of the MIT License. Modified versions must also be distributed under the MIT License and retain this notice.

Full text: [`LICENSE`](LICENSE)

---

## Acknowledgments

- [Go](https://go.dev/) — For a language that makes concurrent services a joy to write
- [PostgreSQL](https://www.postgresql.org/) — The world's most advanced open source database
- [gRPC](https://grpc.io/) & [Protocol Buffers](https://protobuf.dev/) — For efficient service communication
- [fx](https://github.com/uber-go/fx) — For dependency injection that doesn't fight you
- [zap](https://github.com/uber-go/zap) — For blazing fast structured logging
- [Snowflake](https://github.com/bwmarrin/snowflake) — For distributed unique IDs

---

<div align="center">
  <p>Built with Go and C++</p>
  <p><sub>Developed in the open — contributions welcome.</sub></p>
  <p><a href="https://github.com/ghb-n/veloapp">GitHub</a> · <a href="https://github.com/ghb-n/veloapp/issues">Issues</a> · <a href="https://github.com/ghb-n/veloapp/discussions">Discussions</a></p>
</div>
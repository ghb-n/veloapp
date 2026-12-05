<div align="center">

<img src="assets/logo.png" alt="Velo" width="380" />

# Velo

**Real-time messaging, built for speed and privacy.**

[![Go Version](https://img.shields.io/badge/Go-1.26-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![C++ Standard](https://img.shields.io/badge/C%2B%2B-20-02569B?style=flat-square&logo=cplusplus&logoColor=white)](https://isocpp.org/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15-4169E1?style=flat-square&logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![gRPC](https://img.shields.io/badge/gRPC-Protobuf-4285F4?style=flat-square&logo=grpc&logoColor=white)](https://grpc.io/)
[![License](https://img.shields.io/badge/License-MIT-blue?style=flat-square)](LICENSE)
[![Build Status](https://img.shields.io/github/actions/workflow/status/ghb-n/veloapp/ci.yml?branch=main&style=flat-square&logo=githubactions&logoColor=white)](https://github.com/ghb-n/veloapp/actions)
[![Go Report Card](https://goreportcard.com/badge/github.com/ghb-n/veloapp/veloapi?style=flat-square)](https://goreportcard.com/report/github.com/ghb-n/veloapp/veloapi)
[![Codecov](https://img.shields.io/codecov/c/github/ghb-n/veloapp?style=flat-square&logo=codecov&logoColor=white)](https://codecov.io/gh/ghb-n/veloapp)

</div>

---

## Overview

Velo is a real-time messaging platform designed around three principles:

- **Instant delivery** — Messages arrive in milliseconds via persistent WebSocket connections
- **Privacy by default** — End-to-end encryption (in progress), zero server-side plaintext
- **Operational simplicity** — Single binary, embedded migrations, gRPC-native API

The backend is a Go service exposing a **gRPC API** (Protocol Buffers) and a WebSocket gateway for real-time delivery. State is stored in PostgreSQL. The desktop client is written in C++20 for native performance across Linux, macOS, and Windows.

Velo is developed in the open as a reference implementation of a production-grade messaging stack.

---

## Features

| Capability | Status | Details |
|------------|:------:|---------|
| **User authentication** | ✅ | Register, login, JWT access/refresh tokens via gRPC |
| **Direct messaging** | ✅ | One-to-one conversations with message history |
| **Group conversations** | ✅ | Multi-participant rooms with shared message pipeline |
| **Attachments** | ✅ | Image upload/download (10 MB default limit) |
| **Real-time delivery** | ✅ | WebSocket + gRPC streaming for live message sync |
| **Distributed IDs** | ✅ | 64-bit Snowflake IDs (timestamp-ordered, globally unique) |
| **Auto migrations** | ✅ | Embedded SQL migrations applied on startup |
| **gRPC reflection** | ✅ | Full schema discovery for tooling |
| **E2E encryption** | 🚧 | X25519 + Double Ratchet (design phase) |
| **Presence & receipts** | 🚧 | Online status, read receipts, typing indicators |

---

## Architecture

```text
┌─────────────────────────────────────────────────────────────────────┐
│                         velo_desktop (C++20)                        │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────────────────┐  │
│  │   Qt 6 UI    │  │  gRPC Client │  │  WebSocket Client        │  │
│  └──────┬───────┘  └──────┬───────┘  └────────────┬──────────────┘  │
└─────────┼─────────────────┼────────────────────────┼────────────────┘
          │ gRPC            │ gRPC streaming         │ WebSocket
          ▼                 ▼                        ▼
┌─────────────────────────────────────────────────────────────────────┐
│                          velo-api (Go 1.26)                         │
│  ┌────────────────┐ ┌────────────────┐ ┌────────────────────────┐  │
│  │  Auth Service  │ │Conversation Svc│ │  Messaging Service     │  │
│  │  (Register,    │ │  (Create,      │ │  (Send, Get,           │  │
│  │   Login,       │ │   List, Get)   │ │   Subscribe)           │  │
│  │   Refresh)     │ │                │ │                        │  │
│  └───────┬────────┘ └───────┬────────┘ └───────────┬────────────┘  │
│          │                 │                       │               │
│          └─────────────────┼───────────────────────┘               │
│                            ▼                                       │
│                   ┌────────────────┐                               │
│                   │  Repository /  │                               │
│                   │  Service Layer │                               │
│                   └───────┬────────┘                               │
└───────────────────────────┼────────────────────────────────────────┘
                            │ SQL (pgx/v5)
                            ▼
┌─────────────────────────────────────────────────────────────────────┐
│                    PostgreSQL 15 (Docker)                           │
│  ┌─────────┐ ┌──────────────┐ ┌─────────┐ ┌─────────────────────┐ │
│  │ users   │ │conversations │ │messages │ │ attachments         │ │
│  └─────────┘ └──────────────┘ └─────────┘ └─────────────────────┘ │
└─────────────────────────────────────────────────────────────────────┘
```

### Service Contracts (Protobuf)

All APIs are defined in Protocol Buffers (`velo_api/internal/*/*.proto`):

```protobuf
// Auth Service
service AuthService {
  rpc Register (RegisterRequest) returns (AuthResponse);
  rpc Login    (LoginRequest)    returns (AuthResponse);
  rpc Refresh  (RefreshRequest)  returns (TokenResponse);
  rpc Validate (ValidateRequest) returns (ValidateResponse);
}

// Conversation Service
service ConversationService {
  rpc CreateConversation (CreateConversationRequest) returns (Conversation);
  rpc ListConversations  (ListConversationsRequest)  returns (ConversationList);
  rpc GetConversation    (GetConversationRequest)    returns (Conversation);
}

// Messaging Service
service MessagingService {
  rpc SendMessage      (SendMessageRequest)      returns (Message);
  rpc GetMessages      (GetMessagesRequest)      returns (MessageList);
  rpc SubscribeMessages(SubscribeRequest)        returns (stream Message);
}
```

---

## Quick Start

### Prerequisites

- **Docker** ≥ 24.0 & **Docker Compose** ≥ 2.20
- **Go** 1.26+ (for local development)
- **CMake** 3.25+ & C++20 compiler (for desktop client)
- **protoc** + `protoc-gen-go` + `protoc-gen-go-grpc` (for code generation)

### Development Environment

```bash
# 1. Clone
git clone https://github.com/ghb-n/veloapp.git
cd veloapp

# 2. Configure (optional — defaults work for local dev)
cp .env.example .env
cp velo_api/.env.example velo_api/.env

# 3. Start stack
docker-compose up --build

# 4. Verify
grpcurl -plaintext localhost:50051 grpc.health.v1.Health/Check
grpcurl -plaintext localhost:50051 list
```

**Service endpoints:**
- **gRPC API**: `localhost:50051`
- **PostgreSQL**: `localhost:5433` (velo/secretpassword/velodb)

### Optional Tooling (Profiles)

```bash
# Database UI
docker-compose --profile tools up pgadmin   # http://localhost:5050

# Redis cache
docker-compose --profile cache up redis     # localhost:6379

# Monitoring stack
docker-compose --profile monitoring up prometheus grafana
```

### Local Development (Without Docker)

```bash
# Start PostgreSQL only
docker run -d --name velo_db \
  -e POSTGRES_USER=velo -e POSTGRES_PASSWORD=secretpassword -e POSTGRES_DB=velodb \
  -p 5433:5432 postgres:15-alpine

# Run API
cd velo_api
cp .env.example .env
# Edit .env: DATABASE_URL=postgresql://velo:secretpassword@localhost:5433/velodb?sslmode=disable
go run ./cmd/main.go

# Build desktop client
cd ../velo_desktop
cmake -B build -DCMAKE_BUILD_TYPE=Debug
cmake --build build -j
./build/velo_desktop
```

---

## Configuration

All configuration is via environment variables. Two template files are provided:

| File | Scope |
|------|-------|
| `.env.example` | Root-level defaults (ports, feature flags) |
| `velo_api/.env.example` | API-specific (JWT, database pool, rate limits, WebSocket) |

### Key Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DATABASE_URL` | PostgreSQL connection string | *required* |
| `GRPC_PORT` | gRPC server port | `50051` |
| `JWT_SECRET` | Token signing secret (≥32 chars) | *required* |
| `BCRYPT_COST` | Password hashing cost | `12` |
| `SNOWFLAKE_NODE_ID` | Unique node ID (1–1023) | `1` |
| `LOG_LEVEL` | Zap log level | `info` |
| `RATE_LIMIT_RPM` | Requests/minute per IP | `100` |

> **Production**: Use [Docker Secrets](https://docs.docker.com/compose/use-secrets/) instead of `.env` files. See `docker-compose.example.yml` for reference.

---

## API Usage

### gRPC (Primary)

```bash
# List services
grpcurl -plaintext localhost:50051 list

# Register
grpcurl -plaintext -d '{"email":"alice@example.com","password":"secret","display_name":"Alice"}' \
  localhost:50051 auth.AuthService/Register

# Login
grpcurl -plaintext -d '{"email":"alice@example.com","password":"secret"}' \
  localhost:50051 auth.AuthService/Login

# Create conversation
grpcurl -plaintext -d '{"participant_ids":["<user_id>"]}' \
  -H "authorization: Bearer <access_token>" \
  localhost:50051 conversation.ConversationService/CreateConversation

# Send message
grpcurl -plaintext -d '{"conversation_id":"<conv_id>","content":"Hello","content_type":"text"}' \
  -H "authorization: Bearer <access_token>" \
  localhost:50051 messaging.MessagingService/SendMessage

# Subscribe to messages (streaming)
grpcurl -plaintext -d '{"conversation_id":"<conv_id>"}' \
  -H "authorization: Bearer <access_token>" \
  localhost:50051 messaging.MessagingService/SubscribeMessages
```

### WebSocket (Real-time Gateway)

```text
ws://localhost:50051/ws?token=<access_token>
```

Used for browser/Tauri clients. Messages are JSON envelopes:
```json
{"type":"message","payload":{"id":"...","conversation_id":"...","content":"..."},"id":"<snowflake>"}
```

### gRPC-Gateway / Envoy (HTTP/JSON)

For web clients, the production compose includes **Envoy** translating HTTP → gRPC:
```bash
curl -X POST http://localhost:8080/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"alice@example.com","password":"secret"}'
```

---

## Project Structure

```text
veloapp/
├── .github/                    # CI/CD workflows
├── assets/                     # Branding (logo, icons)
├── envoy/                      # Envoy proxy config (gRPC-Gateway)
├── velo_api/                   # Go Backend
│   ├── cmd/main.go             # Entry point
│   ├── internal/
│   │   ├── auth/               # AuthService (gRPC)
│   │   ├── conversation/       # ConversationService (gRPC)
│   │   ├── messaging/          # MessagingService (gRPC + WS)
│   │   ├── database/           # pgx connection + migrations
│   │   ├── config/             # fx-based config loading
│   │   └── grpc/               # Interceptors, health, reflection
│   ├── migrations/             # Embedded SQL migrations
│   ├── Dockerfile              # Multi-stage (builder → distroless)
│   ├── go.mod / go.sum
│   └── .env.example
├── velo_desktop/               # C++20 Desktop Client
│   ├── src/                    # Sources
│   ├── include/                # Headers
│   ├── CMakeLists.txt
│   └── Dockerfile              # Client container (planned)
├── docker-compose.yml          # Development stack
├── docker-compose.example.yml  # Production reference
├── .env.example
├── .dockerignore
├── .gitignore
├── LICENSE
└── README.md
```

---

## Development

### Code Generation

```bash
cd velo_api
# Requires: protoc, protoc-gen-go, protoc-gen-go-grpc
make proto
# Or manually:
protoc --go_out=./internal --go-grpc_out=./internal \
  --go_opt=paths=source_relative --go-grpc_opt=paths=source_relative \
  internal/auth/auth.proto internal/conversation/conversation.proto internal/messaging/messaging.proto
```

### Database Migrations

Migrations are embedded (`go:embed`) and run automatically on startup. To add a migration:

```bash
# 1. Create velo_api/migrations/XXX_description.sql
# 2. Restart API — migration applies idempotently
```

### Testing

```bash
# Go
cd velo_api
go test ./... -v -race -coverprofile=coverage.out
go tool cover -html=coverage.out

# C++
cd velo_desktop/build
ctest --output-on-failure
```

### Linting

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

- [ ] Generate `JWT_SECRET` (`openssl rand -base64 32`)
- [ ] Store all secrets in Docker Secrets / Vault / SealedSecrets
- [ ] Enable TLS for gRPC (mTLS recommended)
- [ ] Configure PostgreSQL backups (WAL-G, pgBackRest, or managed)
- [ ] Deploy monitoring: Prometheus + Grafana (dashboards included)
- [ ] Configure log aggregation (Loki / ELK / cloud logging)
- [ ] Set up alerting (PagerDuty, Opsgenie, etc.)
- [ ] Run migrations before deploy
- [ ] Verify gRPC health checks (`grpc.health.v1.Health/Check`)
- [ ] Configure rate limiting on public endpoints

### Docker Production Build

```bash
# Build production image (distroless)
docker build -t veloapi:v1.0.0 -f velo_api/Dockerfile --target production velo_api

# Deploy with production compose
docker-compose -f docker-compose.example.yml up -d
```

### Kubernetes

Helm chart planned — see `helm/` (coming soon).

---

## Roadmap

| Version | Focus | Key Items |
|---------|-------|-----------|
| **v1.0** | Core Messaging | E2E encryption, message search, push notifications |
| **v1.1** | Rich Communication | Reactions, editing, read receipts, typing indicators, presence |
| **v1.2** | Platform Expansion | Web (React+Tauri), iOS (SwiftUI), Android (Compose) |
| **v2.0** | Scale & Enterprise | Multi-region, retention policies, audit log, SSO, federation |

See [GitHub Projects](https://github.com/ghb-n/veloapp/projects) for detailed tracking.

---

## Contributing

We welcome contributions. Please read [CONTRIBUTING.md](CONTRIBUTING.md) first.

1. Fork → `git checkout -b feature/name`
2. Make changes with tests
3. `golangci-lint run && go test ./...`
4. `git commit -m "feat: description"`
5. Push → Open Pull Request

### Design Principles

- **Simplicity** — Boring, obvious code over clever abstractions
- **Explicitness** — No magic; control flow visible in source
- **Type safety** — Lean on the compiler; test behavior, not implementation
- **Security by default** — Fail closed, validate input, parameterized queries
- **Observability built-in** — Logs, metrics, traces from day one

---

## License

**MIT License** — see [LICENSE](LICENSE) for full text.

Free for personal and commercial use. Modified versions must retain the license notice.

---

## Acknowledgments

- [Go](https://go.dev/) — Concurrency made practical
- [PostgreSQL](https://www.postgresql.org/) — The world's most advanced open-source database
- [gRPC](https://grpc.io/) / [Protocol Buffers](https://protobuf.dev/) — Efficient service contracts
- [fx](https://github.com/uber-go/fx) — Dependency injection without magic
- [zap](https://github.com/uber-go/zap) — Structured, leveled logging
- [Snowflake](https://github.com/bwmarrin/snowflake) — Distributed unique IDs
- [pgx](https://github.com/jackc/pgx) — High-performance PostgreSQL driver

---

<div align="center">
  <p>Built with Go and C++</p>
  <p><sub>Developed in the open — contributions welcome.</sub></p>
  <p>
    <a href="https://github.com/ghb-n/veloapp">GitHub</a> ·
    <a href="https://github.com/ghb-n/veloapp/issues">Issues</a> ·
    <a href="https://github.com/ghb-n/veloapp/discussions">Discussions</a>
  </p>
</div>
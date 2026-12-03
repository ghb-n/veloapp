<div align="center">

<img src="assets/logo.png" alt="Velo" width="420" />

**Real-time messaging, built for speed and privacy.**

[![Go](https://img.shields.io/badge/Go-1.22-00ADD8?style=flat-square&labelColor=555555)](https://go.dev/)
[![C++](https://img.shields.io/badge/C++-02569B?style=flat-square&labelColor=555555)]
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15-4169E1?style=flat-square&labelColor=555555)](https://www.postgresql.org/)
[![Docker](https://img.shields.io/badge/Docker-24%2B-2496ED?style=flat-square&labelColor=555555)](https://www.docker.com/)
[![License](https://img.shields.io/badge/license-MIT-blue?style=flat-square&labelColor=555555)](LICENSE)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen?style=flat-square&labelColor=555555)](https://github.com/ghb-n/veloapp/pulls)

</div>

---

## Overview

Velo is a real-time messaging application designed around three principles: messages should arrive instantly, conversations should remain private, and the codebase should be straightforward to read, extend, and deploy.

The service is a compact Go backend exposing a small HTTP API and a persistent WebSocket channel for live delivery. State lives in PostgreSQL. Clients are built with C++, delivering a consistent native experience on Linux Desktop.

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
| **End-to-end encryption** | 🚧 | In active design; see [Roadmap](#roadmap) |
| **Presence, read receipts, push** | 🚧 | Scheduled for a future release |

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
| **Go 1.25** | Service runtime; statically compiled with a small dependency surface |
| **Gin** | HTTP router with middleware (logging, recovery) |
| **pgx/v5** | PostgreSQL driver with connection pooling |
| **golang.org/x/crypto/bcrypt** | Password hashing |
| **github.com/golang-jwt/jwt/v5** | JWT tokens (planned) |
| **PostgreSQL 15** | Durable storage for accounts, conversations, messages, attachments |
| **Docker** | Multi-stage build → minimal runtime image from static binary |
| **Docker Compose** | Local orchestration of the API and database |
| **Embedded migrations** | `go:embed` SQL migrations applied on startup |

## Engineering Notes

### Distributed Snowflake IDs

Messages, users, and conversations are keyed by 64-bit Snowflake IDs rather than sequential integers. The identifier encodes its own timestamp, which means:

- **Chronological ordering** — sorting by ID is sorting by creation time, with no additional index or column
- **Global uniqueness** — no cross-node coordination is required
- **Horizontal scalability** — multiple API instances generate IDs concurrently without collisions

Layout: `1 unused bit` · `41 timestamp bits` · `10 node bits` · `12 sequence bits`, supporting thousands of operations per second per node.

### WebSocket message broadcasting

Clients upgrade to a WebSocket on connect and subscribe to the conversations they participate in. When a message arrives:

1. The API persists it to PostgreSQL
2. The message is published through the WebSocket hub to every subscribed recipient
3. Clients reconcile against the persisted ID, so ordering remains deterministic even when frames race

Group rooms and direct messages share the same delivery path, which keeps server-side logic uniform and auditable.

### End-to-end encryption (in progress)

Message encryption is designed to live entirely on the client, so the server handles ciphertext only. The planned implementation covers:

- **X25519** key exchange for pairwise sessions
- **Double Ratchet** for forward-secret message keys
- **Client-side key verification** for authenticating conversation participants

---

## Getting Started

### Prerequisites

- [Docker](https://docs.docker.com/get-docker/) and [Docker Compose](https://docs.docker.com/compose/install/)
- [Go 1.25+](https://go.dev/dl/) — only if running the API without Docker

## License

Released under the **MIT License**.

This project may be used, modified, and redistributed — including commercially — under the terms of the MIT License. Modified versions must also be distributed under the MIT License and retain this notice.

Full text: [`LICENSE`](LICENSE)

---

<div align="center">
  <p>Built with Go and C++</p>
  <p><sub>Developed in the open — contributions welcome.</sub></p>
</div>

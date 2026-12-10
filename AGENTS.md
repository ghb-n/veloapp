# AGENTS.md — Instructions for AI agents working in this repo

Project: **veloapp** — real-time messaging platform. Go 1.26 gRPC API (`velo_api/`) + C++20 gRPC desktop client (`velo_desktop/`) + PostgreSQL 15 (Docker).

Goal and deadline are defined in `STATUS.md`: finish the **core working version** before the hard stop on **2026-12-11**. Today is 2026-12-09. Work in priority order; do not expand scope without the user's explicit approval.

## Standing instructions (always in effect)

1. **Read `STATUS.md` and `AUDIT.md` (if present) before starting any task.** They define scope and known defects. `AUDIT.md` is gitignored — never commit it.
2. **Scope discipline.** Only the core loop is in scope unless the user expands it:
   register/login (real JWT) → create chat room → desktop client round-trip. Anything else (messaging, WebSocket, attachments, E2E, Qt UI, CI, README rewrite) is out of scope until the user says otherwise.
3. **Branch.** Never commit to `master`. Work on a feature branch (currently `feat/core-loop`). Commit with a concise message matching repo style (`[features] ...` / `[fix] ...`).
4. **Verify before declaring done.** The definition of done for any change is:
   - `go build ./...` and `go vet ./...` pass in `velo_api/`
   - `docker compose up --build` starts clean; migrations applied automatically
   - grpcurl smoke test passes: register → login (valid JWT, correct `user_id`) → CreateRoom
   - If desktop client is touched: `cmake -B build && cmake --build build` succeeds
5. **Security non-negotiables.** Never commit `.env` files or secrets. Passwords always bcrypt. Login errors must not leak whether an email exists. JWTs must be validated, never trusted unverified. Never log tokens/passwords.
6. **Honesty over polish.** If the README overstates reality, fix the claim, not the claim-checkers. Do not add features to make README true without approval.
7. **Commands that matter:**
   - API dev: `cd velo_api && go run ./cmd` (needs `DATABASE_URL`) or `docker compose up --build`
   - DB only: `docker compose up -d db`
   - Migrations: applied automatically on API boot (goose, embedded at `velo_api/internal/database/db/migrations/`)
   - Regen protobuf (Go): `cd velo_api && protoc --go_out=./internal --go-grpc_out=./internal --go_opt=paths=source_relative --go-grpc_opt=paths=source_relative internal/auth/auth.proto internal/chat/chat.proto`
   - grpcurl list: `grpcurl -plaintext localhost:50051 list`
8. **Conventions.** Standard Go layout (`cmd/`, `internal/`), fx for DI, pgx (pool, not single conn), zap for logs, no `panic` in library code, return wrapped errors at boundaries. C++20, target-scoped CMake, generated protobuf committed next to sources (do not hand-edit `*.pb.*`).
9. **When blocked**, record the blocker in `STATUS.md` under Blockers and stop; do not hack around it.
10. **Update `STATUS.md`** at the end of each work session: what's DONE, what's IN_PROGRESS, next resume step.

## Current priority order (as of 2026-12-09)

1. Make the Go API compile (fix `chat` package, single shared gRPC server)
2. Real auth: bcrypt verify, JWT issue/validate, real `user_id` from DB
3. Config from env (no `log.Fatal`, no hardcoded port/secrets)
4. `pgxpool` + embedded goose migrations on startup
5. gRPC reflection + health checks; wire chat + auth into one server
6. Desktop client: fix CMake C++20, drop hardcoded creds
7. Compose/infra cleanup (migrations mount, init.sh, .gitignore)
8. End-to-end verification → commit → update STATUS.md

See `AUDIT.md` for the full defect inventory with file:line references.

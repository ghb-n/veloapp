# AGENTS.md — Instructions for AI agents working in this repo

Project: **veloapp** — real-time messaging platform. Go 1.26 gRPC API (`velo_api/`) + C++20 gRPC desktop client (`velo_desktop/`) + PostgreSQL 15 (Docker).

Goal and deadline are defined in `STATUS.md`: finish the **core working version** before the hard stop on **2026-12-11**. Today is 2026-12-10. Work in priority order; do not expand scope without the user's explicit approval.

## Standing instructions (always in effect)

1. **Read `STATUS.md` and `AUDIT.md` (if present) before starting any task.** They define scope and known defects. `AUDIT.md` is gitignored — never commit it.
2. **Scope discipline.** In scope (explicitly approved 2026-12-10): register/login (real JWT) → create chat room → **messaging backend** (SendMessage / GetMessages / ListRooms, `room_members` + `messages` tables) → **simple Qt Widgets desktop UI** (login/register, room list, chat view, polling via GetMessages). Still out of scope unless the user expands: WebSocket push, attachments, E2E, receipts, typing indicators, CI, README rewrite, rich/polished Qt UI, packaging. (Presence approved by user 2026-12-10 and implemented.)
3. **Branch.** Never commit to `master`. Work on a feature branch (currently `feat/chat-ui`). Commit with a concise message matching repo style (`[features] ...` / `[fix] ...`).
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
   - Regen protobuf (Go): `cd velo_api && protoc --go_out=. --go-grpc_out=. --go_opt=module=github.com/ghb-n/veloapp/veloapi --go-grpc_opt=module=github.com/ghb-n/veloapp/veloapi internal/auth/auth.proto internal/chat/chat.proto` (requires `protoc-gen-go` and `protoc-gen-go-grpc` on PATH, e.g. via `go install`)
   - Regen protobuf (C++): `cd velo_desktop && protoc -I../velo_api/internal/<svc> --cpp_out=. --grpc_out=. --plugin=protoc-gen-grpc=$(which grpc_cpp_plugin) ../velo_api/internal/<svc>/<svc>.proto` — generates next to sources, do not copy .proto files into velo_desktop
   - grpcurl list: `grpcurl -plaintext localhost:50051 list`
8. **Conventions.** Standard Go layout (`cmd/`, `internal/`), fx for DI, pgx (pool, not single conn), zap for logs, no `panic` in library code, return wrapped errors at boundaries. C++20, target-scoped CMake, generated protobuf committed next to sources (do not hand-edit `*.pb.*`).
9. **When blocked**, record the blocker in `STATUS.md` under Blockers and stop; do not hack around it.
10. **Update `STATUS.md`** at the end of each work session: what's DONE, what's IN_PROGRESS, next resume step.
11. **When finish the code** Ask to user if the wants to make the push to the repository and to which branch

## Current priority order (as of 2026-12-10)

Messaging backend + themed Qt Widgets UI are done and verified (see STATUS.md). Remaining:
1. Commit the messaging + themed UI work on `feat/chat-ui`
2. Polish pass on the Qt UI only if the user asks
3. Anything beyond the approved scope requires explicit user approval first

See `AUDIT.md` for the full defect inventory with file:line references.

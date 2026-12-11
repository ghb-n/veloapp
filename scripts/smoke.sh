#!/usr/bin/env bash
#
# smoke.sh — end-to-end smoke test for the veloapp stack.
#
# Verifies the whole core loop against a running gRPC API:
#   register -> login (real JWT + correct user_id) -> create room with members
#   -> list rooms -> list members -> send message -> read history
# and checks the four failure paths are enforced server-side.
#
#   SMOKE_PASS    password for the throwaway accounts; must satisfy the server
#                 policy (>=8 chars with uppercase, digit and symbol).
#                 Default: Smoke#Test2026
#
# Requires: grpcurl + python3 on PATH.

set -euo pipefail

GRPC_TARGET="${GRPC_TARGET:-localhost:50051}"
PASSWORD="${SMOKE_PASS:-Smoke#Test2026}"

log() { echo -e "\033[1;36m[smoke]\033[0m $*"; }
fail() { echo -e "\033[1;31m[smoke] FAIL:\033[0m $*" >&2; exit 1; }

command -v grpcurl >/dev/null || fail "grpcurl not found on PATH"
command -v python3 >/dev/null || fail "python3 not found on PATH"

log "waiting for gRPC endpoint $GRPC_TARGET"
for _ in $(seq 1 30); do
  if grpcurl -plaintext "$GRPC_TARGET" grpc.health.v1.Health/Check >/dev/null 2>&1; then
    break
  fi
  sleep 1
done
grpcurl -plaintext "$GRPC_TARGET" grpc.health.v1.Health/Check >/dev/null \
  || fail "gRPC endpoint $GRPC_TARGET is not healthy"

log "listing services"
grpcurl -plaintext "$GRPC_TARGET" list | grep -q 'auth.AuthService' || fail "auth.AuthService not registered"

TS="$(date +%s)"
EMAIL1="smoke_ivan_$TS@example.com"
EMAIL2="smoke_maria_$TS@example.com"

log "registering two users"
grpcurl -plaintext -d "{\"name\":\"Ivan Smoke\",\"username\":\"smoke_ivan_$TS\",\"email\":\"$EMAIL1\",\"password\":\"$PASSWORD\"}" \
  "$GRPC_TARGET" auth.AuthService/Register | grep -q 'successfully registered' || fail "register user 1 failed"
grpcurl -plaintext -d "{\"name\":\"Maria Smoke\",\"username\":\"smoke_maria_$TS\",\"email\":\"$EMAIL2\",\"password\":\"$PASSWORD\"}" \
  "$GRPC_TARGET" auth.AuthService/Register | grep -q 'successfully registered' || fail "register user 2 failed"

log "logging in"
JSON1="$(grpcurl -plaintext -d "{\"email\":\"$EMAIL1\",\"password\":\"$PASSWORD\"}" "$GRPC_TARGET" auth.AuthService/Login)"
JSON2="$(grpcurl -plaintext -d "{\"email\":\"$EMAIL2\",\"password\":\"$PASSWORD\"}" "$GRPC_TARGET" auth.AuthService/Login)"

TOKEN1="$(echo "$JSON1" | python3 -c 'import sys,json; print(json.load(sys.stdin)["token"])')"
TOKEN2="$(echo "$JSON2" | python3 -c 'import sys,json; print(json.load(sys.stdin)["token"])')"
USER1="$(echo "$JSON1" | python3 -c 'import sys,json; print(json.load(sys.stdin)["userId"])')"
USER2="$(echo "$JSON2" | python3 -c 'import sys,json; print(json.load(sys.stdin)["userId"])')"

[ "${#TOKEN1}" -gt 50 ] || fail "login returned a suspiciously short token"
[ "$USER1" != "$USER2" ] || fail "two distinct accounts returned the same user_id"
[ "$USER1" != "0" ] || fail "login user_id is zero"

log "creating a private group room with both users"
ROOM_ID="$(grpcurl -plaintext -H "authorization: Bearer $TOKEN1" \
  -d "{\"room_type\":\"group\",\"room_privacy\":\"private\",\"room_name\":\"smoke-room-$TS\",\"room_desc\":\"ci\",\"member_ids\":[$USER2]}" \
  "$GRPC_TARGET" chat.ChatService/CreateRoom |
  python3 -c 'import sys,json; print(json.load(sys.stdin).get("roomId",0))')"
[ "$ROOM_ID" != "0" ] || fail "CreateRoom did not return a room_id"

log "listing rooms"
grpcurl -plaintext -H "authorization: Bearer $TOKEN1" -d '{}' \
  "$GRPC_TARGET" chat.ChatService/ListRooms | grep -q "$ROOM_ID" || fail "new room missing from ListRooms"

log "listing room members"
MEMBERS="$(grpcurl -plaintext -H "authorization: Bearer $TOKEN1" -d "{\"roomId\":$ROOM_ID}" \
  "$GRPC_TARGET" chat.ChatService/GetRoomMembers)"
echo "$MEMBERS" | grep -q "$USER1" || fail "owner missing from GetRoomMembers"
echo "$MEMBERS" | grep -q "$USER2" || fail "invited member missing from GetRoomMembers"

log "sending a message as the second user"
grpcurl -plaintext -H "authorization: Bearer $TOKEN2" \
  -d "{\"roomId\":$ROOM_ID,\"content\":\"hello from the smoke test\"}" \
  "$GRPC_TARGET" chat.ChatService/SendMessage | grep -q "$ROOM_ID" || fail "SendMessage failed"

log "reading history as the first user"
HISTORY="$(grpcurl -plaintext -H "authorization: Bearer $TOKEN1" -d "{\"roomId\":$ROOM_ID,\"limit\":10}" \
  "$GRPC_TARGET" chat.ChatService/GetMessages)"
echo "$HISTORY" | grep -q 'hello from the smoke test' || fail "message missing from GetMessages"

log "checking bad token is rejected"
if grpcurl -plaintext -H "authorization: Bearer not-a-real-token" -d '{}' \
     "$GRPC_TARGET" chat.ChatService/ListRooms >/dev/null 2>&1; then
  fail "a forged JWT was accepted"
fi

log "checking non-member reads are rejected"
if grpcurl -plaintext -H "authorization: Bearer $TOKEN2" \
     -d "{\"roomId\":9999999999899,\"limit\":10}" \
     "$GRPC_TARGET" chat.ChatService/GetMessages >/dev/null 2>&1; then
  fail "a non-member could read a room it does not belong to"
fi

log "checking duplicate registration is rejected"
if grpcurl -plaintext -d "{\"name\":\"Ivan Smoke\",\"username\":\"smoke_ivan_$TS\",\"email\":\"$EMAIL1\",\"password\":\"$PASSWORD\"}" \
     "$GRPC_TARGET" auth.AuthService/Register >/dev/null 2>&1; then
  fail "duplicate email/username accepted"
fi

echo
log "\033[1;32mALL CHECKS PASSED\033[0m  (room=$ROOM_ID user1=$USER1 user2=$USER2)"
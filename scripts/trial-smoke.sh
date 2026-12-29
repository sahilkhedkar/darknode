#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
WORK_DIR="$(mktemp -d)"
OLD_PID=""
CANDIDATE_PID=""
PROXY_PID=""

cleanup() {
  for pid in "$PROXY_PID" "$OLD_PID" "$CANDIDATE_PID"; do
    if [[ -n "$pid" ]] && kill -0 "$pid" 2>/dev/null; then kill "$pid" 2>/dev/null || true; fi
  done
  rm -rf "$WORK_DIR"
}
trap cleanup EXIT

echo "[trial] building binaries from a clean module"
go build -o "$WORK_DIR/demo-api" "$ROOT_DIR/cmd/demo-api"
go build -o "$WORK_DIR/traffic-replay" "$ROOT_DIR/cmd/traffic-replay"

wait_for() {
  local url="$1"
  for _ in $(seq 1 40); do
    if curl -fsS "$url" >/dev/null 2>&1; then return 0; fi
    sleep 0.1
  done
  echo "service did not become ready: $url" >&2
  return 1
}

run_trial() {
  local name="$1"
  local path="$2"
  echo "[trial:$name] capturing synthetic traffic for $path"
  PORT=18100 DEMO_BUG_MODE=none "$WORK_DIR/demo-api" >/dev/null 2>&1 &
  local capture_pid=$!
  "$WORK_DIR/traffic-replay" -listen 127.0.0.1:18180 -upstream http://127.0.0.1:18100 -recordings "$WORK_DIR/recordings" >/dev/null 2>&1 &
  local proxy_pid=$!
  wait_for http://127.0.0.1:18100/health
  wait_for http://127.0.0.1:18180/health
  curl -fsS "http://127.0.0.1:18180$path" >/dev/null
  kill "$proxy_pid" "$capture_pid" 2>/dev/null || true
  wait "$proxy_pid" "$capture_pid" 2>/dev/null || true

  PORT=18101 DEMO_BUG_MODE=none "$WORK_DIR/demo-api" >/dev/null 2>&1 &
  OLD_PID=$!
  PORT=18102 DEMO_BUG_MODE=missing-field "$WORK_DIR/demo-api" >/dev/null 2>&1 &
  CANDIDATE_PID=$!
  wait_for http://127.0.0.1:18101/health
  wait_for http://127.0.0.1:18102/health
  "$WORK_DIR/traffic-replay" replay -recordings "$WORK_DIR/recordings" \
    -old http://127.0.0.1:18101 -candidate http://127.0.0.1:18102 \
    -format text -output "$WORK_DIR/$name-report.txt" >/dev/null
  grep -q 'different=1' "$WORK_DIR/$name-report.txt"
  kill "$OLD_PID" "$CANDIDATE_PID" 2>/dev/null || true
  wait "$OLD_PID" "$CANDIDATE_PID" 2>/dev/null || true
  OLD_PID=""
  CANDIDATE_PID=""
  echo "[trial:$name] PASS"
}

cd "$ROOT_DIR"
run_trial basic /users/1
run_trial health /health
run_trial noisy /clock
echo "[trial] PASS: 3 local trial profiles completed"

#!/usr/bin/env bash
set -euo pipefail

# Bersihkan proses yang masih memegang port backend (default :8080) agar air bisa restart mulus.
PORT="${PORT:-8080}"
PORT="${PORT#:}"

if ! command -v lsof >/dev/null 2>&1; then
  exit 0
fi

PIDS="$(lsof -ti "tcp:${PORT}" -sTCP:LISTEN 2>/dev/null || true)"
if [[ -z "${PIDS}" ]]; then
  exit 0
fi

for pid in ${PIDS}; do
  kill -TERM "${pid}" 2>/dev/null || true
done

# Tunggu sebentar agar proses sempat menutup koneksi dengan rapi.
for _ in {1..10}; do
  REMAINING="$(lsof -ti "tcp:${PORT}" -sTCP:LISTEN 2>/dev/null || true)"
  if [[ -z "${REMAINING}" ]]; then
    exit 0
  fi
  sleep 0.1
done

for pid in ${REMAINING}; do
  kill -KILL "${pid}" 2>/dev/null || true
done

exit 0

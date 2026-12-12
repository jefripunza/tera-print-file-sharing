#!/usr/bin/env bash
set -euo pipefail

# Pastikan aset dist frontend sudah tersedia untuk web/embed.go.
# Hanya bangun ulang frontend bila web/dist/index.html belum ada atau AIR_BUILD_FE=1.
if [[ "${AIR_BUILD_FE:-0}" == "1" ]] || [[ ! -f "web/dist/index.html" ]]; then
  (cd web && npm run build)
fi

mkdir -p tmp
go build -o ./tmp/main .

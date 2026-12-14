#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd "$script_dir/../../../../backend"

if ! command -v swag >/dev/null 2>&1; then
  printf '%s\n' 'swag не найден. Установите CLI согласно backend/README.md.' >&2
  exit 1
fi
if ! command -v npx >/dev/null 2>&1; then
  printf '%s\n' 'npx не найден. Установите Node.js и npm для генерации Redoc.' >&2
  exit 1
fi

swag init --generalInfo cmd/server/main.go --output docs --parseInternal --outputTypes json
npx @redocly/cli build-docs docs/swagger.json --output docs/swagger.html

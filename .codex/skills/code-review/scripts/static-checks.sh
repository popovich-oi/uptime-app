#!/usr/bin/env bash
set -uo pipefail

root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../../../.." && pwd)"
if (( $# == 0 )); then
  printf 'Использование: %s backend|frontend [backend|frontend]\n' "$0" >&2
  exit 2
fi
backend=0
frontend=0
for part in "$@"; do
  case "$part" in
    backend) backend=1 ;;
    frontend) frontend=1 ;;
    *) printf 'Неизвестная часть: %s\n' "$part" >&2; exit 2 ;;
  esac
done
failed=0
run_check() {
  printf '\n> %s\n' "$*"
  if "$@"; then
    printf 'OK\n'
  else
    printf 'ОШИБКА: %s\n' "$*" >&2
    failed=1
  fi
}
if (( backend )); then
  cd "$root/backend" || exit 2
  if command -v go >/dev/null 2>&1 && command -v gofmt >/dev/null 2>&1; then
    check_gofmt() {
      local files
      files="$(gofmt -l .)" || return 1
      if [[ -n "$files" ]]; then printf '%s\n' "$files"; return 1; fi
    }
    run_check check_gofmt
    run_check go vet ./...
  else
    printf 'ПРОПУЩЕНО: Go или gofmt не найден.\n' >&2
    failed=1
  fi
fi
if (( frontend )); then
  cd "$root/frontend" || exit 2
  if command -v npm >/dev/null 2>&1 && [[ -x node_modules/.bin/eslint && -x node_modules/.bin/tsc ]]; then
    run_check npm run lint
    run_check ./node_modules/.bin/tsc --noEmit --incremental false
  else
    printf 'ПРОПУЩЕНО: npm или локальные зависимости ESLint/TypeScript не найдены.\n' >&2
    failed=1
  fi
fi
exit "$failed"

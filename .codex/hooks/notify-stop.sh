#!/usr/bin/env bash
set -euo pipefail

cat >/dev/null

if ! osascript -e 'display notification "Работа завершена" with title "Codex"' >/dev/null; then
  echo 'Не удалось отправить уведомление macOS.' >&2
fi

echo '{}'

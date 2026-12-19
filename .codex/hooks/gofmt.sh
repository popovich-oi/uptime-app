#!/usr/bin/env bash
set -euo pipefail

# 1. Потребляем stdin (payload от Codex)
cat >/dev/null

# 2. Проверка gofmt — ок
command -v gofmt >/dev/null 2>&1 || { echo '{}'; exit 0; }

# 3. Поиск изменённых .go файлов
# ⚠️ Нюанс: git diff --name-only сравнивает working tree с index.
#    Если Codex уже сделал `git add` (apply_patch иногда это делает),
#    нужно использовать --cached. Безопаснее — оба варианта:
while IFS= read -r file; do
  [ -f "$file" ] && gofmt -w "$file"
done < <(
  git diff --name-only --diff-filter=ACM 2>/dev/null | grep '\.go$' ||
  git diff --cached --name-only --diff-filter=ACM 2>/dev/null | grep '\.go$' ||
  true
)

echo '{}'
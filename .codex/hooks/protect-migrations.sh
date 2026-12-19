#!/usr/bin/env bash
set -euo pipefail

root="$(git rev-parse --show-toplevel)"

node -e '
  const fs = require("fs");
  const path = require("path");
  const { spawnSync } = require("child_process");

  function deny(reason) {
    console.log(JSON.stringify({ hookSpecificOutput: {
      hookEventName: "PreToolUse",
      permissionDecision: "deny",
      permissionDecisionReason: reason,
    }}));
    process.exit(0);
  }

  let payload;
  try {
    payload = JSON.parse(fs.readFileSync(0, "utf8"));
  } catch (error) {
    deny(`Не удалось прочитать данные hook для защиты миграций: ${error.message}`);
  }

  const root = process.argv[1];
  const cwd = payload.cwd || root;
  const input = payload.tool_input;
  const paths = [];
  if (input && typeof input === "object") {
    for (const key of ["file_path", "path"]) {
      if (typeof input[key] === "string") paths.push(input[key]);
    }
  }
  // apply_patch передаёт пути изменяемых файлов в заголовках патча.
  const patch = typeof input === "string" ? input : input?.patch || input?.input || "";
  if (typeof patch === "string") {
    for (const match of patch.matchAll(/^\*\*\* (?:Add File|Update File|Delete File|Move to): (.+)\r?$/gm)) paths.push(match[1]);
  }

  const migrations = path.join(root, "backend", "migrations");
  const candidates = paths.map((item) => path.resolve(cwd, item)).filter((file) => {
    const relative = path.relative(migrations, file);
    return relative !== "" && relative !== ".." && !relative.startsWith(".." + path.sep) && !path.isAbsolute(relative);
  });
  if (!candidates.length) {
    console.log("{}");
    process.exit(0);
  }

  const head = spawnSync("git", ["rev-parse", "--verify", "--quiet", "HEAD"], { cwd: root });
  if (head.error || (head.status !== 0 && head.status !== 1)) {
    deny("Не удалось проверить HEAD при защите миграций.");
  }
  if (head.status === 1) {
    console.log("{}");
    process.exit(0);
  }
  const result = spawnSync("git", ["ls-tree", "-rz", "--full-tree", "--name-only", "HEAD", "--", "backend/migrations/"], { cwd: root, encoding: "utf8" });
  if (result.error || result.status !== 0) deny("Не удалось получить список закоммиченных миграций.");
  const committed = new Set(result.stdout.split("\0").filter(Boolean));
  const protectedFiles = candidates.map((file) => path.relative(root, file).split(path.sep).join("/")).filter((file) => committed.has(file));
  if (protectedFiles.length) deny(`Нельзя изменять или удалять закоммиченные миграции: ${[...new Set(protectedFiles)].join(", ")}. Создайте новую миграцию.`);
  console.log("{}");
' "$root"

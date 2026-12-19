#!/usr/bin/env bash
set -euo pipefail

root="$(git rev-parse --show-toplevel)"

node -e '
  const fs = require("fs");
  const path = require("path");
  const { spawnSync } = require("child_process");

  let payload;
  try {
    payload = JSON.parse(fs.readFileSync(0, "utf8"));
  } catch (error) {
    console.error("Не удалось прочитать данные hook для ESLint:", error.message);
    process.exit(2);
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
  // apply_patch передаёт пути в заголовках патча.
  const patch = typeof input === "string" ? input : input?.patch || input?.input || "";
  if (typeof patch === "string") {
    for (const match of patch.matchAll(/^\*\*\* (?:Add File|Update File|Delete File|Move to): (.+)$/gm)) paths.push(match[1]);
  }

  const frontend = path.resolve(root, "frontend");
  const files = [...new Set(paths.map((item) => path.resolve(cwd, item)).filter((file) => {
    const relative = path.relative(frontend, file);
    return relative !== "" && relative !== ".." && !relative.startsWith(".." + path.sep) &&
      !path.isAbsolute(relative) && /\.(?:[cm]?[jt]s|[jt]sx)$/.test(file) &&
      fs.existsSync(file) && fs.statSync(file).isFile();
  }))];

  if (files.length) {
    const eslint = path.join(frontend, "node_modules", ".bin", "eslint");
    console.error("ESLint проверяет:", files.map((file) => path.relative(frontend, file)).join(", "));
    const result = spawnSync(eslint, ["--no-warn-ignored", "--", ...files], {
      cwd: frontend,
      stdio: ["ignore", 2, 2],
    });
    if (result.error) console.error("Не удалось запустить ESLint:", result.error.message);
    if (result.error || result.status !== 0) process.exit(2);
  }

  console.log("{}");
' "$root"

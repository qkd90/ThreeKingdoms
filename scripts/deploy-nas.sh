#!/usr/bin/env bash
# 兼容原 Bash 入口，部署由 Windows PowerShell 访问 R: 挂载盘。
set -euo pipefail

cd "$(dirname "$0")/.."
exec powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts/deploy-nas.ps1 "$@"

#!/usr/bin/env bash
# 一键部署到极空间：本地打包 → 上传归档与 compose.yaml → 远端导入镜像并重建容器。
# 连接信息写在项目根目录的 .deploy.env（可参考 .deploy.env.example），也可直接用环境变量覆盖。
set -euo pipefail

cd "$(dirname "$0")/.."

if [ -f .deploy.env ]; then
  set -a
  . ./.deploy.env
  set +a
fi

: "${NAS_HOST:?请先在 .deploy.env 或环境变量中设置 NAS_HOST（极空间地址）}"
NAS_USER="${NAS_USER:-root}"
NAS_PORT="${NAS_PORT:-22}"
NAS_DIR="${NAS_DIR:-/vol1/docker/jiangguan}"
COMPOSE_PROJECT="${COMPOSE_PROJECT:-jiangguan-duel}"
DOCKER="${DOCKER:-docker}"

echo "==> 本地打包"
go run ./cmd/package-image

ARCHIVE="$(ls -1t dist/jiangguan-v*.tar | head -1)"
echo "==> 上传 $ARCHIVE 与 compose.yaml 到 $NAS_USER@$NAS_HOST:$NAS_DIR"
ssh -p "$NAS_PORT" "$NAS_USER@$NAS_HOST" "mkdir -p '$NAS_DIR'"
scp -P "$NAS_PORT" "$ARCHIVE" compose.yaml "$NAS_USER@$NAS_HOST:$NAS_DIR/"

echo "==> 远端导入镜像并重建容器"
ssh -p "$NAS_PORT" "$NAS_USER@$NAS_HOST" \
  "cd '$NAS_DIR' && $DOCKER load -i '$(basename "$ARCHIVE")' && $DOCKER compose -p '$COMPOSE_PROJECT' up -d"

echo "==> 部署完成"

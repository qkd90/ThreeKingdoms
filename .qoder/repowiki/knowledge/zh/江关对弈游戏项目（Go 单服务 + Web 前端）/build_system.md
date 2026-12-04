## 1. 使用的工具与总体方案

该项目采用 **原生 `go build`** 作为唯一的编译入口，制品产出收敛为两种形式：

- 单一静态链接的 Linux amd64 二进制 `jiangguan`（CGO 关闭、`-trimpath -ldflags=-s -w`），可直接裸运行。
- 一个符合 OCI 规范的自包含容器镜像压缩包 `.tar`，内部仅包含 `data/` 目录 + 可执行文件，无基础镜像依赖（`FROM scratch`）。

构建由 Go 程序 `cmd/package-image` 驱动；同时提供 Shell 脚本 `scripts/deploy-nas.sh`，将「本地打包 → 上传归档与 compose.yaml → 远端导入镜像并重建容器」串联成一键部署极空间（NAS）流程。不存在 Makefile —— 所有构建逻辑写在 Go 源码和 Bash 脚本中，CI YAML 未发现。

## 2. 关键文件

| 文件 | 作用 |
| --- | --- |
| `go.mod` / `go.sum` | 模块声明 `module jiangguan-duel`，`go 1.25.0`，唯一业务依赖 `modernc.org/sqlite v1.44.3`（纯 Go SQLite，从而支持 CGO=0） |
| `cmd/package-image/main.go` | 核心构建器：交叉编译 → ELF 校验 → 组装 tar 镜像包 |
| `scripts/deploy-nas.sh` | 极空间 NAS 一键部署：调用 `go run ./cmd/package-image` 后 SSH/SCP 上传并 `docker load` 重建 |
| `.deploy.env.example` | NAS 连接变量模板（NAS_HOST、NAS_USER、NAS_PORT、NAS_DIR、COMPOSE_PROJECT、DOCKER），`.deploy.env` 被 gitignore 排除 |
| `Dockerfile` | 官方多阶段构建（buildx 多架构），`HEALTHCHECK CMD ["/jiangguan", "healthcheck"]` |
| `compose.yaml` | Compose 编排，固定镜像 `jiangguan:v1.4`，`pull_policy: never`，映射 `GAME_PORT` 到 `28647`，卷 `jiangguan-data:/data`，开启 `no-new-privileges:true` |
| `.run/Jiangguan-deploy-nas.run.xml` | PyCharm/IDEA Run Configuration，执行 `bash scripts/deploy-nas.sh` |
| `.run/Jiangguan-package-amd64.run.xml` | IDEA Run Configuration，执行 `go run ./cmd/package-image` |
| `.dockerignore` / `.gitignore` | 构建与版本控制排除规则 |

## 3. 架构与流程

### 3.1 `cmd/package-image` 构建管线（发布用）

入口函数 `packageImage()` 顺序执行：

1. **根目录校验**：要求从含 `Dockerfile` 的项目根目录执行，否则报错。
2. **dist 目录约束**：工作目录必须存在且解析后等于相对路径 `dist`，防止把产物写到任意位置。
3. **临时工作区**：`os.MkdirTemp(root, ".jiangguan-build-")` 生成隔离 stage 目录，defer 清理。
4. **交叉编译**：通过 `GOOS=linux GOARCH=amd64 CGO_ENABLED=0` 调用 `$GOROOT/bin/go`，参数 `-buildvcs=false -trimpath -ldflags=-s -w -o <binary>`。
5. **架构强校验**：用 `debug/elf` 打开产物，断言 `Machine == elf.EM_X86_64`；同时检查不存在 `PT_INTERP` 段（即非动态链接），保证后续 `FROM scratch` 能跑起来。
6. **生成镜像包**：`writeImage()` 构造 tar.gz layer（含 `data/`、`data/.keep`、`jiangguan`，UID/GID 均为 `10001`），再拼装 `config.json` + `manifest.json`（OCI layout 格式），输出到 `dist/jiangguan-v1.4.tar`。
7. **旧包清理**：`cleanOldArchives()` 匹配旧包名并删除，只保留最新一份。
8. **SHA-256 输出**：打印生成的归档 SHA-256。

版本字符串集中在 `cmd/package-image/main.go` 常量中：`imageName = "jiangguan"`、`version = "v1.4"`（注释说明每次改动代码后加 1）、`imageTag = imageName + ":" + version`、`archiveName = imageName + "-" + version + ".tar"`、`gamePort = "28647"`；历史正则 `oldRelease = regexp.MustCompile(^jiangguan(-duel)?-[0-9]{8}-[0-9]{6}([.-][0-9]{3})?$)` 表明此前曾使用 `yyyyMMdd-HHmmss` 风格版本号。

### 3.2 Dockerfile 构建管线（多架构镜像）

使用多阶段构建：

- **build 阶段**：基础镜像 `--platform=$BUILDPLATFORM golang:1.25-alpine`，接受 `TARGETOS/TARGETARCH ARG`，先 `go mod download` 再复制源码与 `web` 目录，`CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w"`。
- **scratch 阶段**：仅拷贝 `/out/`，暴露端口 `28647`，挂载 `/data` volume，以 `USER 10001:10001` 运行，`HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 CMD ["/jiangguan", "healthcheck"]`，ENTRYPOINT `["/jiangguan"]`。

### 3.3 NAS 部署脚本 (`scripts/deploy-nas.sh`)

脚本以 `set -euo pipefail` 严格模式运行，依次：

1. `cd "$(dirname "$0")/.."` 切回项目根目录；
2. 若存在 `.deploy.env` 则 `set -a` 加载其变量；
3. 通过 `${VAR:?msg}` 强制要求设置 `NAS_HOST`，默认 `NAS_USER=root`、`NAS_PORT=22`、`NAS_DIR=/vol1/docker/jiangguan`、`COMPOSE_PROJECT=jiangguan-duel`、`DOCKER=docker`；
4. 执行 `go run ./cmd/package-image` 产生产物；
5. 通过 `ls -1t dist/jiangguan-v*.tar | head -1` 选取最新归档，SSH 创建远端目录后用 `scp` 上传归档与 `compose.yaml`；
6. 远端执行 `docker load -i '<arch>' && docker compose -p '<project>' up -d`。

脚本依赖 ssh/scp 连通性与远端的 `docker` 命令；`.deploy.env` 不会被提交（见 `.gitignore`）。

### 3.4 Compose 编排

`compose.yaml` 定义服务 `jiangguan`，镜像固定为 `jiangguan:v1.4`，`pull_policy: never`，端口 `"${GAME_PORT:-28647}:28647"`，卷 `jiangguan-data:/data`，`restart: unless-stopped`，安全选项 `no-new-privileges:true`。

环境变量契约来自 `compose.yaml` 与 `Dockerfile` 共同约定：`COOKIE_SECURE`（默认 0）、`TRUSTED_ORIGIN`（默认空）由 Compose 透传；`LISTEN_ADDR=:28647`、`DATA_DIR=/data` 在 Dockerfile 中注入。

### 3.5 开发调试

PyCharm/IDEA 配置包括 `.run/Jiangguan-local.run.xml`、`.run/Jiangguan-package-amd64.run.xml`（`go run ./cmd/package-image`）以及新增的 `.run/Jiangguan-deploy-nas.run.xml`（`bash scripts/deploy-nas.sh`）。
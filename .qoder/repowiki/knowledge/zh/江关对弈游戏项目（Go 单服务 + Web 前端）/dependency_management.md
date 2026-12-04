## 概述

本项目是一个单进程 Go Web 服务，除 Go 标准库外只引入一个外部运行时依赖：通过 `modernc.org/sqlite` 以纯 Go/C 静态链接方式嵌入 SQLite。没有 Node.js 前端依赖（Web 资源为直接内嵌的 HTML/CSS/JS 静态文件），也没有 vendoring、私有仓库或 GOPRIVATE 配置。

## 核心文件

- `go.mod`：声明模块名 `jiangguan-duel`，Go 版本 `1.25.0`，显式 require 仅有 `modernc.org/sqlite v1.44.3`。
- `go.sum`：锁定所有传递依赖的 hash 校验和，包含 modernc.org 系列编译工具链（libc/mathutil/memory）、golang.org/x/exp/sys、github.com/google/uuid、dustin/go-humanize、mattn/go-isatty、ncruces/go-strftime、remyoudompheng/bigfft 等。
- `scripts/deploy-nas.sh`：基于 Go modules 构建产物发布到 NAS（极空间）的部署脚本，其本地打包步骤执行 `go run ./cmd/package-image`（由 `cmd/package-image/main.go` 入口触发最终 `go build`），是项目对外分发二进制的主要路径。
- `.deploy.env.example`：部署所需的凭据与环境变量模板（NAS_HOST、NAS_USER、NAS_PORT、NAS_DIR、COMPOSE_PROJECT、DOCKER），`set -a/. .env; set +a` 形式加载后通过 `GOOS/GOARCH` 参数传入 `docker-compose` 远程重建容器；该文件不被提交，实际写入 `.deploy.env`。
- `Dockerfile`：使用 `FROM golang:1.25-alpine` 作为构建镜像，明确设置 `GOPROXY=https://proxy.golang.org,direct`（覆盖 `ENV GOPROXY=$GOPROXY`），并在 `CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w"` 下生成静态二进制；HEALTHCHECK 已改用 `CMD ["/jiangguan", "healthcheck"]`。
- `compose.yaml`：服务镜像名已同步为 `jiangguan:v1.1`（`image: jiangguan:v1.1`），`pull_policy: never` 配合 `scripts/deploy-nas.sh` 的远端 `docker load -i` + `compose up -d` 流程使用.

## 架构与约定

1. **零 vendor 目录**：未使用 `go mod vendor`，依赖完全通过 Go modules 代理网络下载，提交产物仅为 `go.mod` + `go.sum`。
2. **SQLite 采用 modernc 实现**：选择 `modernc.org/sqlite` 而非 CGO sqlite C 绑定，是为了实现真正的“单一可执行文件”目标——结合 `CGO_ENABLED=0` 构建得到不带系统级共享库的外部发行物。
3. **无私有仓库 / GOPRIVATE**：代码库中不存在自定义 `GOPROXY`、`GONOSUMDB`、`GOPRIVATE` 或 `go.work` 多模块工作区配置；公开分支默认走官方 module proxy `https://proxy.golang.org`（在 Dockerfile 构建阶段显式声明）。脚本侧则不接触 Go 依赖代理，仅负责把已构建好的归档上传并远程导入。
4. **前端无包管理器**：`web/assets/` 下为手写的 HTML/CSS/JS，`index.html` 直接引用这些本地文件，不存在 `package.json` 或 npm/yarn 锁文件。
5. **发布链路统一为 `go build`**：无论是 `cmd/package-image/main.go`、`Dockerfile` 还是 `scripts/deploy-nas.sh`，最终都调用同一 `go build` 命令生成二进制，避免产生两种互不兼容的产物。

## 约束与约定

- 新增 Go 间接依赖需在 `go.mod` 的 `require` 块中体现，并通过 `go.sum` 校验和锁定版本（由 `go get` / `go mod tidy` 维护）。
- 模块语言版本被固定为 `go 1.25.0`，升级时会影响所有 Go 工具链使用者的兼容性（见 `go.mod` 首行）；`Dockerfile` 构建镜像同样使用 `golang:1.25-alpine` 与之对齐。
- 公开构建必须保持 `CGO_ENABLED=0` 以保证产物无共享库依赖；修改 `go.mod` 后应重新运行 `go build` 校验是否能成功静态编译。
- NAS 相关部署凭据只能存在于本地 `.deploy.env`（`.gitignore` 已排除），不得提交。
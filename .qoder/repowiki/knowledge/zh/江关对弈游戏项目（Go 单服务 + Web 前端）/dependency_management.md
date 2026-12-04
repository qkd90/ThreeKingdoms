## 概述

本项目是一个单进程 Go Web 服务（`jiangguan-duel`），除 Go 标准库外只引入一个外部运行时依赖：`modernc.org/sqlite v1.44.3`，通过 `CGO_ENABLED=0` 以纯 Go/C 静态链接方式嵌入 SQLite，保证构建产物为单一可执行文件。没有 Node.js 前端依赖（Web 资源由 `go:embed` 直接内嵌的 HTML/CSS/JS 静态文件组成），也没有 vendoring、私有仓库或 GOPRIVATE 配置。

新增业务文件 `ai.go`（电脑战术、弃牌记忆、响应概率估算）、`hulao.go`/`hulao_test.go`（虎牢关两阶段战斗）与 `flow.go` 中对 `team-turn` 分支的处理均仅使用 Go 标准库（`cmp`、`fmt`、`slices` 等），未新增第三方依赖，因此 `go.mod` 的 require 列表保持不变。

## 核心文件

- `go.mod`：声明模块名 `jiangguan-duel`，Go 版本 `1.25.0`，显式 require 仅有 `modernc.org/sqlite v1.44.3`；其余依赖均为 indirect（modernc.org 系列编译工具链 libc/mathutil/memory、golang.org/x/exp sys、github.com/google/uuid、dustin/go-humanize、mattn/go-isatty、ncruces/go-strftime、remyoudompheng/bigfft）。
- `go.sum`：锁定所有传递依赖的 hash 校验和，并被提交到版本库（`.gitignore` 未忽略 `go.sum`）。
- `.gitignore`：仅忽略 `/data/`、`/dist/`、`/*.exe`、`.hallmark/`、`.idea/` 以及部署凭据 `.deploy.env`；**未忽略 `go.sum`**，因此依赖锁文件被提交到版本库。
- `Dockerfile`：使用 `FROM golang:1.25-alpine` 作为构建镜像，ARG `GOPROXY=https://proxy.golang.org,direct` + ENV `GOPROXY=$GOPROXY`，并在 `CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w"` 下生成静态二进制，最终 `FROM scratch` 多阶段产物。
- `scripts/deploy-nas.sh`：基于 Go modules 将已构建产物发布到 NAS（极空间）的脚本，本地打包步骤走 `go run ./cmd/package-image`，脚本侧不接触 Go 依赖代理，仅上传归档并远程 `docker load -i` + `compose up -d`。
- `.deploy.env.example`：部署所需凭据与环境变量模板（NAS_HOST、NAS_USER、NAS_PORT、NAS_DIR、COMPOSE_PROJECT、DOCKER），由 `set -a/. .env; set +a` 形式加载后传给 `docker-compose`；该示例文件不被提交，实际写入的 `.deploy.env` 被 `.gitignore` 排除。
- `web/assets/`：手写的 HTML/CSS/JS，`index.html` 直接引用这些本地文件，不存在 `package.json` 或 npm/yarn 锁文件。

## 架构与约定

1. **零 vendor 目录**：未使用 `go mod vendor`，依赖完全通过 Go modules 代理网络下载，提交产物仅为 `go.mod` + `go.sum`。
2. **SQLite 采用 modernc 实现**：选择 `modernc.org/sqlite v1.44.3` 而非 CGO sqlite C 绑定，是为了实现真正的“单一可执行文件”目标——结合 `CGO_ENABLED=0` 构建得到不带系统级共享库的外部发行物。
3. **无私有仓库 / GOPRIVATE**：代码库中不存在自定义 `GOPROXY`、`GONOSUMDB`、`GOPRIVATE` 或 `go.work` 多模块工作区配置；公开构建默认走官方 module proxy `https://proxy.golang.org`（在 Dockerfile 构建阶段通过 ARG 与 ENV 显式声明，构建时先 `go mod download` 再拷贝源文件 `COPY *.go ./`）。
4. **前端无包管理器**：前端资源由 `go:embed` 内嵌，无需任何 JS 包管理器参与。
5. **发布链路统一为 `go build`**：无论是 `cmd/package-image/main.go`、`Dockerfile` 还是 `scripts/deploy-nas.sh`，最终都调用同一 `go build` 命令生成二进制。
6. **新增业务功能不引入新第三方依赖**：最近的 `ai.go`、`hulao.go`、`flow.go` 等变更仅扩展游戏逻辑，未修改 `go.mod`/`go.sum`，说明业务代码遵循“优先标准库”的引入约束。

## 约束与约定

- 新增 Go 间接依赖需在 `go.mod` 的 `require` 块中体现，并通过 `go.sum` 校验和锁定版本（由 `go get` / `go mod tidy` 维护）。由于 `go.sum` 被纳入 Git 跟踪，拉取后的首次构建会进行 hash 校验。
- 模块语言版本被固定为 `go 1.25.0`，升级时会影响所有 Go 工具链使用者的兼容性；`Dockerfile` 构建镜像同样使用 `golang:1.25-alpine` 与之对齐。
- 公开构建必须保持 `CGO_ENABLED=0` 以保证产物无共享库依赖；修改 `go.mod` 后应重新运行 `go build` 校验是否能成功静态编译。
- NAS 相关部署凭据只能存在于本地 `.deploy.env`（`.gitignore` 已排除），不得提交。
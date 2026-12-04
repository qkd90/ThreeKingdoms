## 1. 使用的工具与总体方案

该项目采用 **原生 `go build`** 作为唯一的编译入口，所有制品产出最终收敛为两种形式：

- 单一静态链接的 Linux amd64 二进制 `jiangguan`（CGO 关闭、`-trimpath -ldflags=-s -w`），可直接裸运行。
- 一个符合 OCI 规范的自包含容器镜像压缩包 `.tar`，内部仅包含 `data/` 目录 + 可执行文件，无基础镜像依赖（使用 `FROM scratch`）。

构建由 Go 程序 `cmd/package-image` 驱动，Dockerfile 是另一条并行构建路径（主要用于多平台镜像）。不存在 Makefile、Shell 脚本或 CI YAML —— 所有构建逻辑都写在 Go 源码中。

## 2. 关键文件

| 文件 | 作用 |
| --- | --- |
| `go.mod` / `go.sum` | 模块声明 `module jiangguan-duel`，`go 1.25.0`，唯一业务依赖 `modernc.org/sqlite v1.44.3`（纯 Go SQLite 实现，从而支持 CGO=0） |
| `cmd/package-image/main.go` | 核心构建器：交叉编译 → 校验 ELF → 组装 tar 镜像包 |
| `Dockerfile` | 官方 Docker 多阶段构建（buildx 多架构） |
| `compose.yaml` | Compose 本地编排，固定拉取镜像 `jiangguan-duel:1.0.0` |
| `.run/Jiangguan-package-amd64.run.xml` | IDEA Run Configuration，执行 `go run ./cmd/package-image` |
| `.dockerignore` / `.gitignore` | 构建排除规则 |

## 3. 架构与流程

### 3.1 `cmd/package-image` 构建管线（发布用）

入口函数 `packageImage()` 顺序执行以下步骤：

1. **根目录校验**：要求从含 `Dockerfile` 的项目根目录执行，否则报错。
2. **dist 目录约束**：工作目录必须存在且解析后等于相对路径 `dist`，防止把产物写到任意位置。
3. **临时工作区**：`os.MkdirTemp(root, ".jiangguan-build-")` 生成隔离 stage 目录，defer 清理。
4. **交叉编译**：通过 `GOOS=linux GOARCH=amd64 CGO_ENABLED=0` 调用 `$GOROOT/bin/go`，参数 `-buildvcs=false -trimpath -ldflags=-s -w -o <binary>`。
5. **架构强校验**：用 `debug/elf` 打开产物，断言 `Machine == elf.EM_X86_64`；同时检查不存在 `PT_INTERP` 段（即非动态链接），否则返回错误。这条校验保证了后续 `FROM scratch` 能跑起来。
6. **生成镜像包**：`writeImage()` 构造 tar.gz layer（含 `data/`、`data/.keep`、`jiangguan`，UID/GID 均为 `10001`），再拼装 `config.json` + `manifest.json`（OCI layout 格式），最终输出到 `dist/jiangguan-duel_1.0.0_linux_amd64.tar`。
7. **旧包清理**：`cleanOldArchives()` 匹配旧包名并删除，只保留最新一份。
8. **SHA-256 输出**：打印生成的归档 SHA-256。

版本字符串被硬编码在常量中：
```go
const imageTag   = "jiangguan-duel:1.0.0"
const archiveName = "jiangguan-duel_1.0.0_linux_amd64.tar"
```
历史版本匹配正则 `oldRelease = ^jiangguan-duel-[0-9]{8}-[0-9]{6}([.-][0-9]{3})?$` 表明此前曾使用 `yyyyMMdd-HHmmss` 风格的版本号，当前已统一回 `1.0.0`。

### 3.2 Dockerfile 构建管线（多架构镜像）

使用多阶段构建：

- **build 阶段**：基础镜像 `--platform=$BUILDPLATFORM golang:1.25-alpine`，接受 `TARGETOS/TARGETARCH ARG`，先 `go mod download` 再复制源码与 `web` 目录，`CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w"`。
- **scratch 阶段**：仅拷贝 `/out/`，暴露端口 `28647`，挂载 `/data` volume，以 `USER 10001:10001` 运行，`HEALTHCHECK` 调用 `jiangguan healthcheck`。

### 3.3 Compose 编排

`compose.yaml` 定义服务 `jiangguan`，镜像固定为 `jiangguan-duel:1.0.0`，`pull_policy: never`（禁止自动拉取），映射 `GAME_PORT`（默认 28647）到容器 `28647`，绑定 `jiangguan-data:/data`，并开启 `no-new-privileges:true` 安全选项。

环境变量契约来自 `compose.yaml` 与 `Dockerfile` 共同约定：
- `COOKIE_SECURE`（默认 0）、`TRUSTED_ORIGIN`（默认空）——Compose 透传
- `LISTEN_ADDR=:28647`、`DATA_DIR=/data`——构建期注入的运行时环境变量

### 3.4 开发调试

IDEA 配置 `.run/Jiangguan-local.run.xml`（未读取内容，但命名对应本地调试）与 `.run/Jiangguan-package-amd64.run.xml`（执行 `go run ./cmd/package-image`）两个 Run Configuration。

## 4. 约定与约束

- **不可交叉编译产物用于 `FROM scratch`**：`cmd/package-image` 中的 ELF 段校验会拒绝任何带 `PT_INTERP` 的动态链接二进制；因此发布构建必须 `CGO_ENABLED=0` 且目标为纯 Go 二进制（依赖 `modernc.org/sqlite` 而非 `mattn/go-sqlite3`）。
- **构建入口固定**：生产制品只能通过 `go run ./cmd/package-image`（或等价命令）生成，没有 Makefile/脚本兜底。
- **工作目录强制约束**：必须在项目根目录执行，且相对路径必须是 `dist`（代码显式 `rel != "dist"` 时返回错误）。
- **端口固定**：容器内监听端口硬编码为 `28647`，由 `Dockerfile ENV LISTEN_ADDR=:28647` 与 `compose.yaml` 的端口映射共同体现。
- **镜像标签固定**：image tag 与归档文件名均在 `cmd/package-image` 中以字符串字面量给出，未引入独立的版本变量或 git tag 联动机制。
- **用户身份**：镜像内统一使用 `10001:10001`（UID/GID），二进制 mode `0755`，数据目录与保持文件 mode `0755`/`0644`。
- **健康检查**：ENTRYPOINT 为 `/jiangguan`，HEALTHCHECK 执行 `CMD ["/jiangguan", "healthcheck"]`，间隔 30s / 超时 5s / start-period 5s / retries 3。
- **数据持久化**：`/data` 是唯一 volume 挂载点，容器侧 `mkdir -p /out/data && touch /out/data/.keep` 在构建期创建占位文件。
- **依赖最小化**：`go.mod` 中除 sqlite 外均为 indirect 依赖，无任何额外构建框架库。
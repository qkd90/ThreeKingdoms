## 概述

本项目是一个单进程 Go Web 服务，除 Go 标准库外只引入一个外部运行时依赖：通过 `modernc.org/sqlite` 以纯 Go/C 静态链接方式嵌入 SQLite。没有 Node.js 前端依赖（Web 资源为直接内嵌的 HTML/CSS/JS 静态文件），也没有 vendoring、私有仓库或 GOPRIVATE 配置。

## 核心文件

- `go.mod`：声明模块名 `jiangguan-duel`，Go 版本 `1.25.0`，仅显式 require `modernc.org/sqlite v1.44.3`。
- `go.sum`：锁定所有传递依赖的 hash 校验和，包含 modernc.org 系列编译工具链（libc/mathutil/memory）、golang.org/x/exp/sys/mod/tools、github.com/google/uuid、dustin/go-humanize、mattn/go-isatty 等。
- `cmd/package-image/main.go`：打包阶段将 web 资产嵌入可执行文件的入口，属于构建期逻辑而非第三方依赖。

## 架构与约定

1. **零 vendor 目录**：未使用 `go mod vendor`，依赖完全通过 Go modules 代理网络下载，提交产物仅为 `go.mod` + `go.sum`。
2. **SQLite 采用 modernc 实现**：选择 `modernc.org/sqlite` 而非 CGO sqlite C 绑定，是为了实现真正的“单一可执行文件”目标——配合 `GOOS=linux GOARCH=amd64 go build -o` 即可得到不带系统级共享库的外部发行物（见 Dockerfile/compose.yaml 编排的构建流程）。
3. **无私有仓库 / GOPRIVATE**：代码库中不存在 `.env` 中的 `GOPRIVATE`、`GONOSUMDB`、`GOPROXY` 自定义或 `go.work` 多模块工作区配置，默认使用 Go 官方 module proxy。
4. **前端无包管理器**：`web/assets/` 下为手写的 HTML/CSS/JS，`index.html` 直接引用这些本地文件，不存在 `package.json` 或 npm/yarn 锁文件；因此该类别对前端部分不适用。

## 约束与约定

- 新增 Go 间接依赖需在 `go.mod` 的 `require` 块中体现，并通过 `go.sum` 校验和锁定版本（由 `go get` / `go mod tidy` 维护）。
- 模块语言版本被固定为 `go 1.25.0`，升级时会影响所有 Go 工具链使用者的兼容性（见 `go.mod` 首行）。
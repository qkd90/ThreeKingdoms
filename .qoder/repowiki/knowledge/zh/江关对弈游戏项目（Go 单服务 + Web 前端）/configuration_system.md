## 配置方式概览

本项目没有使用任何第三方配置库，也没有 `config/` 目录或 `.env`、`.yaml`（除 Compose 外）形式的配置文件。全部运行时配置通过进程启动前的环境变量注入，结合 `go:embed` 内嵌前端资源，由单个 Go 可执行文件在运行期直接读取。

## 关键文件

- `main.go`：唯一承载所有配置读取逻辑的位置——`LISTEN_ADDR`、`TRUSTED_ORIGIN`、`DATA_DIR`、`COOKIE_SECURE`、`ADMIN_NAMES` 均在此解析。
- `compose.yaml`：编排环境变量的声明点，对 `COOKIE_SECURE`、`TRUSTED_ORIGIN`、`GAME_PORT` 提供 shell 变量回退。
- `Dockerfile`：构建期镜像中写入默认值（`ENV LISTEN_ADDR=:28647 DATA_DIR=/data`、`EXPOSE 28647`、`VOLUME ["/data"]`），并以 `CMD ["/jiangguan", "healthcheck"]` 暴露健康检查入口；容器内以非特权用户 `10001:10001` 运行。
- `cmd/package-image/main.go`：打包工具把编译后的二进制与静态 Web 资源打入 OCI Image，并生成一份 JSON 描述层（含 `Config`、`Layers`、`RepoTags`），用于记录镜像元数据——此处的 `config` 是打包器自身的中间状态结构体，并非应用配置加载路径。
- `admin.go`：包含 `parseAdminNames(raw string)` 辅助函数，将 `ADMIN_NAMES` 按逗号切分并转为小写键的 map，供认证层判定管理员权限。

## 架构与约定

### 1. 配置来源单一：纯 `os.Getenv` 字符串
所有开关都从 `os.Getenv` 取字符串后就地转换，没有任何统一的 Config struct、无结构化校验框架、无配置热重载：

| 环境变量 | 取值形式 | 默认值 / 行为 | 所在位置 |
|---|---|---|---|
| `LISTEN_ADDR` | 字符串（如 `:28647`、`host:port`） | `:28647` | `main.go` main() |
| `TRUSTED_ORIGIN` | Origin 单值 | 空则不启用跨域白名单 | `main.go` run() |
| `DATA_DIR` | 文件系统路径 | `data`（当前目录相对路径） | `main.go` run()，随后被 `filepath.Abs` 转绝对路径 |
| `COOKIE_SECURE` | `"1"` 启用 HTTPS-only Cookie | 非 `"1"` 即关闭 | `main.go` run() |
| `ADMIN_NAMES` | 逗号分隔的用户名列表 | 空则为空管理员集合 | `main.go` run() → `parseAdminNames` |

### 2. 安全相关开关集中在启动时
`main()` 先判断第二个参数是否为 `healthcheck`（此时用内置 HTTP client 轮询 `/healthz` 并检查 `http.StatusOK`），再调用 `run(addr)` 进入正式服务流程；`run()` 完成跨域信任源添加（`http.CrossOriginProtection`）→ 打开数据库 → 组装 `server` struct → 设置 `http.Server` 超时（ReadHeader/Read/Write/Idle 四个 timeout）→ 注册信号监听退出。

### 3. SQLite 持久化位置与环境绑定
`openDatabase(ctx, dir)` 会用 `os.MkdirAll(dir, 0700)` 保证目录存在且权限为 `0700`，然后拼接 `jiangguan.sqlite` 并用 `url.URL` + `_pragma` query 参数开启 `busy_timeout(5000)`、`foreign_keys(1)`、`journal_mode(WAL)`。连接池被强制设为 `MaxOpenConns=1` / `MaxIdleConns=1`，注释说明这是为了避免同一进程内 SQLite 写事务互相抢占锁。

### 4. Compose 作为部署级“配置清单”
`compose.yaml` 只定义服务、端口映射、`environment` 和 `volumes`：

- `ports` 使用 `${GAME_PORT:-28647}` 做宿主机端口映射回退。
- `COOKIE_SECURE` 与 `TRUSTED_ORIGIN` 通过 shell 变量注入进容器。
- volumes 挂载到 `/data`（与 Dockerfile 中的 VOLUME 一致），容器内 `DATA_DIR=/data` 对应宿主卷。

### 5. 无 secret 管理机制
密码等敏感信息不走环境变量注入：密码存放在 SQLite 的 `users.salt` 与 `password_hash` 字段，使用 `crypto/pbkdf2.Key` + 16 字节随机 salt + SHA-256 + 600,000 轮数存储（见 `admin.go` 中的 adminResetPassword）。Session 的过期时间、会话表（`sessions`）亦落盘 SQLite，而非内存或 Redis。

## 约束与规则

1. **所有运行时可调项必须通过 `os.Getenv` 显式声明** —— 新增配置需同步修改 `main.go` 中的 `run()` 分支及 `Dockerfile`/`compose.yaml` 两处，目前不存在配置注册中心或自动扫描机制。
2. **`DATA_DIR` 在运行期会被 `filepath.Abs` 规范化** —— 无论传入的是相对路径还是绝对路径，SQLite 最终总是使用绝对路径（且统一走 `filepath.ToSlash`），因此 `DATA_DIR` 不应依赖 Windows 风格的路径前缀；容器环境下建议直接给 `/data`。
3. **`ADMIN_NAMES` 仅做大小写无关匹配，不做长度、格式校验** —— `parseAdminNames` 直接 `strings.ToLower(strings.TrimSpace(part))`，空片段会被跳过，但没有最小长度或非空白校验，语义上只接受“用户名”。
4. **`COOKIE_SECURE` 只有精确等于 `"1"` 才生效** —— 其他任意值（包括空串）均视为关闭 Secure Cookie，不存在布尔模糊解析，避免误开。
5. **跨域白名单每次请求不会重建** —— 若 `TRUSTED_ORIGIN` 为空，`run()` 内的 `origin` 会被 `nil` 传递到 `routes()` 再 `http.NewCrossOriginProtection()`，即实际在首次路由构造时决定策略。
6. **容器健康检查入口固定为子命令 `healthcheck`** —— `Dockerfile` HEALTHCHECK 与 `main()` 的参数分支强耦合，任何调整需两边同时修改。
7. **配置无热更新** —— 全部在进程启动阶段读一次，重启服务才能生效（这也是 SIGINT/SIGTERM 优雅关停流程被实现的配套原因）。

## 小结

该仓库的配置系统极度精简：**Go 代码内硬编码的环境变量名 + `Dockerfile` 的 `ENV` 默认值 + `compose.yaml` 的编排级注入**三者组合。没有配置文件格式选型、没有 schema 校验、没有 feature flag 体系；安全性方面通过 `no-new-privileges`、非特权用户 ID、`secure_cookie` 标志与 PBKDF2 哈希共同实现。扩展新配置时，需要手动补充这三处，并注意默认值与文档的一致性。
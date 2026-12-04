## 配置方式概览

本项目没有使用任何第三方配置库，也没有 `config/` 目录、`.env`（除 `.deploy.env`）或 `.yaml`（除 Compose 外）形式的运行时配置文件。全部运行时配置通过进程启动前的环境变量注入，结合 `go:embed` 内嵌前端资源，由单个 Go 可执行文件在运行期直接读取。

## 关键文件

- `main.go`：唯一承载所有应用级配置读取逻辑的位置——`LISTEN_ADDR`、`TRUSTED_ORIGIN`、`DATA_DIR`、`COOKIE_SECURE`、`ADMIN_NAMES` 均在此解析；同时包含 healthcheck 子命令分支与 `openDatabase`/`upgradeRoomSeats` 数据库初始化逻辑。
- `admin.go`：包含 `parseAdminNames(raw string)` 辅助函数，将 `ADMIN_NAMES` 按逗号切分并转为小写键的 map；`adminResetPassword` 使用 PBKDF2 哈希用户密码。
- `auth.go`：定义 `defaultAIDelayMS = 2000`、`minAIDelayMS = 1200`、`maxAIDelayMS = 4000`、`aiDelayStepMS = 200`、`aiStandard = 1`、`aiExpert = 2`、`aiHell = 3` 等常量；`user` 结构体暴露 `AIDelayMS` / `AIDifficulty` 字段，登录注册会话读取时用 `COALESCE(p.ai_delay_ms, defaultAIDelayMS)` 回退默认值；`saveSettings` 以 `[minAIDelayMS, maxAIDelayMS]` 区间与 `(delay-minAIDelayMS)%aiDelayStepMS == 0` 校验玩家个人设置，写入 `user_settings`。
- `ai.go`：实现电脑战术计算（`aiTactics`），其中 `countCards: difficulty == aiHell` 控制地狱难度下启用弃牌记忆与公开手牌计数，并在响应概率估算中根据目标武将技能（如 `longdan`、`qingguo`、`wusheng`、`jijiu`、`kanpo`）调整可用牌池计数。
- `hulao.go`：声明虎牢关两阶段战斗的配置常量（`hulaoBossSeat = 3`、`hulaoBossRole = "lvbu"`、`hulaoGuardHP = 8`、`hulaoFinaleHP = 7`、`hulaoReshuffleCap = 2`、`hulaoRally`、`hulaoRecast`），并提供 `nextHulaoTurn`（守关阶段吕布在两名联军之间行动，决战阶段按存活座次推进）与 `startHulaoFinale`（进入决战阶段时重置吕布 HP/手牌/延时牌状态）。
- `flow.go`：`applyPending` 优先处理 `team-turn` 分支，校验目标是己方未行动角色并推进 `m.RegularSeat`；`stepAI(seat, difficulty int)` 接收 `difficulty`，当 `difficulty >= aiExpert` 时调用 `aiTactics(...).response()`，专家及以上难度额外依据《三国杀》规则做更细的目标选择与弃牌判定。
- `Dockerfile`：构建期写入默认值（`ENV LISTEN_ADDR=:28647 DATA_DIR=/data`、`EXPOSE 28647`、`VOLUME ["/data"]`），`ENTRYPOINT ["/jiangguan"]`，并以非特权 `USER 10001:10001` 与 `HEALTHCHECK CMD ["/jiangguan", "healthcheck"]` 提供健康检查。
- `compose.yaml`：编排层声明镜像 `jiangguan:v1.1`、端口映射、`environment`、`volumes`，并把 `COOKIE_SECURE`、`TRUSTED_ORIGIN` 注入容器。
- `scripts/deploy-nas.sh`：面向极空间 NAS 的一键部署脚本，先 `cd` 回项目根目录，再 source 可选的 `.deploy.env`，用 `go run ./cmd/package-image` 本地打包镜像与 compose，SCP 上传到远端后 `docker load -i` 导入镜像并以 `docker compose -p <COMPOSE_PROJECT> up -d` 重建服务。
- `.deploy.env.example`：NAS 连接参数模板（`NAS_HOST`/`NAS_USER`/`NAS_PORT`/`NAS_DIR`/`COMPOSE_PROJECT`/`DOCKER`），说明 `.deploy.env` 不会被提交。
- `cmd/package-image/main.go`：打包器把编译后的二进制与静态 Web 资源打入 OCI Image，并生成一份 JSON 描述层（含 `Config`、`Layers`、`RepoTags`），用于记录镜像元数据——此处的 `config` 是打包器自身的中间状态结构体，并非应用配置加载路径。
- `.run/Jiangguan-deploy-nas.run.xml`：PyCharm 运行配置，封装对 `scripts/deploy-nas.sh` 的触发。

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
`compose.yaml` 当前声明镜像 `image: jiangguan:v1.1`，`pull_policy: never`，`restart: unless-stopped`，仅暴露 `COOKIE_SECURE`、`TRUSTED_ORIGIN`、`GAME_PORT`（宿主机 `${GAME_PORT:-28647}`）、挂载卷 `jiangguan-data:/data`，并通过 `security_opt` 施加 `no-new-privileges:true`。

### 5. NAS 一键部署通道
`scripts/deploy-nas.sh` 提供了除 Docker 本机外的第三条配置/部署通路：依赖 `.deploy.env`（示例见 `.deploy.env.example`），默认 SSH 到 `root@$NAS_HOST:$NAS_PORT`，目标目录为 `NAS_DIR`，并使用 `COMPOSE_PROJECT` 作为 compose 项目名决定数据卷名。脚本以 `set -euo pipefail` 保证失败即停，`NAS_HOST` 为必填项（`${NAS_HOST:?}`），其余带默认值；它同时上传 `compose.yaml` 到远端，因此远端服务的环境变量仍由这份 compose 决定。

### 6. 无 secret 管理机制
密码等敏感信息不走环境变量注入：密码存放在 SQLite 的 `users.salt` 与 `password_hash` 字段，使用 `crypto/pbkdf2.Key` + 16 字节随机 salt + SHA-256 + 600,000 轮数存储（见 `admin.go` 中的 adminResetPassword）。Session 的过期时间、会话表（`sessions`）亦落盘 SQLite，而非内存或 Redis。

### 7. 玩家个人配置走 `user_settings` 表（新增）
新接入的两个运行时可调项不再走环境变量，而是采用「前端保存 → 后端校验 → `user_settings(ai_delay_ms, ai_difficulty)`」模式：

| 配置项 | 取值范围 / 枚举 | 默认值 | 来源 | 生效位置 |
|---|---|---|---|---|
| `AIDelayMS` | `int` ∈ `[minAIDelayMS=1200, maxAIDelayMS=4000]`，步长 `aiDelayStepMS=200`，即 1.2 / 1.4 / … / 4.0 秒 | `defaultAIDelayMS = 2000` | `/api/settings` → `saveSettings` 校验后写入 `user_settings` | `rooms.go` 读 `ai_delay_ms` 计算 `AINextAt` |n| `AIDifficulty` | `int` ∈ `{aiStandard=1, aiExpert=2, aiHell=3}` | `aiStandard` | `/api/settings` 校验 `[1,3]` 后写入 `user_settings` | `flow.go` `stepAI(seat, difficulty)` 传入 AI 决策引擎 | 读取侧统一用 `COALESCE(p.ai_delay_ms, defaultAIDelayMS)` 与 `COALESCE(p.ai_difficulty, aiStandard)` 做 left join 回退，`main.go` 建表语句中对 `ai_difficulty` 附加 `CHECK (ai_difficulty BETWEEN 1 AND 3)`。

此外，房间主人的 `ai_delay_ms` 还参与房间持久化时的 AI 调度：`room.save()` 先把 `AINextAt` 置 0，再于 `playing` 阶段且 `aiSeat() >= 0` 时读取 `user_settings.ai_delay_ms` 推算 `time.Now().UnixMilli() + delay` 写出 `AINextAt`。

### 8. 新增模式的专属常量
- 虎牢关：`hulao.go` 中以 `const` 集中声明 Boss 座号、名称、守卫/决战 HP、洗刷次数上限与动作名，避免散落魔法数字。
- 3v3 回合：`flow.go` 中 `applyPending` 优先处理 `team-turn` 分支，配合 `three_v_three.go` 的 `RegularSeat` / `Acted` / `RoundFirst` 驱动按阵营轮流推进。

## 约束与规则

1. **所有运行时可调项必须通过 `os.Getenv` 显式声明** —— 新增配置需同步修改 `main.go` 中的 `run()` 分支及 `Dockerfile`/`compose.yaml` 两处；此外若该配置需要在 NAS 侧生效，还需更新 `.deploy.env.example` 与 `scripts/deploy-nas.sh`，目前不存在配置注册中心或自动扫描机制。
2. **`DATA_DIR` 在运行期会被 `filepath.Abs` 规范化** —— 无论传入的是相对路径还是绝对路径，SQLite 最终总是使用绝对路径（且统一走 `filepath.ToSlash`），因此 `DATA_DIR` 不应依赖 Windows 风格的路径前缀；容器环境下建议直接给 `/data`。
3. **`ADMIN_NAMES` 仅做大小写无关匹配，不做长度、格式校验** —— `parseAdminNames` 直接 `strings.ToLower(strings.TrimSpace(part))`，空片段会被跳过，但没有最小长度或非空白校验，语义上只接受“用户名”。
4. **`COOKIE_SECURE` 只有精确等于 `"1"` 才生效** —— 其他任意值（包括空串）均视为关闭 Secure Cookie，不存在布尔模糊解析，避免误开。
5. **跨域白名单每次请求不会重建** —— 若 `TRUSTED_ORIGIN` 为空，`run()` 内的 `origin` 会被 `nil` 传递到 `routes()` 再 `http.NewCrossOriginProtection()`，即实际在首次路由构造时决定策略。
6. **容器健康检查入口固定为子命令 `healthcheck`** —— `Dockerfile` HEALTHCHECK 与 `main()` 的参数分支强耦合，任何调整需两边同时修改。
7. **配置无热更新** —— 全部在进程启动阶段读一次，重启服务才能生效（这也是 SIGINT/SIGTERM 优雅关停流程被实现的配套原因）。
8. **`.deploy.env` 明确忽略提交** —— 示例注释写明“.deploy.env 不会被提交”，连接信息只能放在本地文件或运行环境中覆盖；脚本要求 `NAS_HOST` 必须存在，否则报错退出。
9. **镜像版本与 Compose 镜像名必须成对维护** —— `Dockerfile` 产出 `/out/jiangguan` 二进制，Compose 中 `image: jiangguan:v1.1` 与 `.deploy-nas.sh` 中 `ls -1t dist/jiangguan-v*.tar` 的归档命名约定共同约束版本一致性。
10. **`AIDelayMS` 档位严格受限** —— `saveSettings` 拒绝不在 `[1200, 4000]` 区间内或不能整除 200 的值，返回「电脑行动间隔须为 1.2 至 4.0 秒，每档 0.2 秒」；`signedInUser` 登录时同样用 `COALESCE(p.ai_delay_ms, defaultAIDelayMS)` 回填，缺失记录的默认值为 2000ms。
11. **`AIDifficulty` 为离散枚举** —— 只允许 1/2/3，超出范围返回「AI 难度须为 1、2 或 3」；新建用户注册时直接赋 `defaultAIDelayMS` 与 `aiStandard`，无需 `user_settings` 行即可正确显示初始值。
12. **AI 难度影响行为但不影响网络配置** —— `AIDelayMS` 只控制 AI 行动时间戳（`AINextAt`）与前端交互节奏；`AIDifficulty` 只在 `stepAI` 里传入 `aiTactics` 决定弃牌记忆、响应概率估算与目标选择的精细程度（地狱难度额外 `countCards=true`）。